# Interfaces

## Return-to-Work Briefing, Automation Proxy & Runtime Execution Layer Contracts (#139, #127)

- **Return-to-Work Briefing HTTP, CLI & TUI Interfaces (`internal/scene/briefing.go`, `internal/server/scene_handlers.go`, `cmd/darkmatter/query.go`, `internal/tui/projection.go`):**
  - `GET/HEAD /api/scene/v1/return-to-work-briefing` (behind `ZeroSecretGate` and `RemoteViewAuthorizer`) accepts `repo`, `since_seq`, `since_revision`, `baseline_ref`, and `window_id`, returning `darkmatter.return_to_work_briefing.v1` with `read_only: true`, `grants_authority: false`, `derived_from_conversation_summary: false`, `execution_state` (`running | idle | unknown`), `cursor`, `window_state`, `deduplication`, `summary`, `resources`, and separated buckets (`waiting_for_authority`, `typed_external_prerequisites`, `changed_material_scope`, `unresolved_obligations`, `attempted_failed_checks`, `stale_proof`, `agent_reported_done`, `independently_qualified`, `published`, `active_work`, `missing_coverage`).
  - `darkmatter query --view briefing [--since-seq N] [--since-revision REV] [--baseline-ref REF] [--window-id ID]` embeds `briefing` in `darkmatter.local_query.v1` strictly read-only.
  - `darkmatter tui` adds view `7` (`--view briefing` / `ViewBriefing`) projecting `scene.BuildReturnToWorkBriefing`.
  - `WorkspaceJournalSnapshot` (`internal/workstation/journal.go`) adds optional `pinned_briefing_cursor` (`since_seq`, `since_revision`, `baseline_ref`, `window_id`, `pinned_at`, `grants_authority: false`).
- **Automation Control Proxy HTTP & Web Adapter Interfaces (`internal/amnionbridge/automation.go`, `web/morphogenesis/{local_http_adapter,preview_adapter}.js`, `web/darkmatter-ui.js`):**
  - Loopback + `X-Amnion-Token` routes: `GET/POST /api/amnion/v1/automation/rules`, `POST /api/amnion/v1/automation/preview` (dry-run zero dispatch/write/cost), `POST /api/amnion/v1/automation/rules/{ruleId}/{enable|pause|resume|cancel}`, `GET /api/amnion/v1/automation/occurrences`, and `POST /api/amnion/v1/automation/prerequisites/resolve`. Upstream absence fails closed with `501 unsupported` or `503 unavailable` (`local_scheduler_created: false`, `local_task_store_created: false`).
  - `local_http_adapter.js` and allowlist-safe `preview_adapter.js` expose `fetchReturnToWorkBriefing`, `fetchAutomationRules`, `previewAutomationRule`, `controlAutomationRule`, `fetchAutomationOccurrences`, and `resolveScopedPrerequisite`.
  - `web/darkmatter-ui.js` exports `RETURN_TO_WORK_BRIEFING_SCHEMA`, `ATTENTION_STATE_META`, `createAttentionStateBadge`, and `projectReturnToWorkBriefingFromSnapshot`, mounting `[data-action="briefing-toggle"]`, `[data-drawer="briefing"]`, `[data-attention-state]`, `[data-briefing-automation="true"]`, and `[data-automation-action="preview|pause|resume|cancel"]`.
- **Runtime Adapter Admission & Execution Layer Interfaces (`internal/workstation/{runtime_adapters,execution_layers,workload}.go`, `internal/server/workstation_handlers.go`):**
  - `GET /api/v1/workstation/runtime-adapters` returns `darkmatter.runtime_adapters.v1` enriched with live probe fields (`probe_status`, `probe_detail`, `probe_duration_ms`, `rootless`, `daemon_reachable`, `linux_vm_provider`, `linux_vm_accounted`, `supported_capabilities`, `unsupported_reasons`), `layer_diagnostics` (`darkmatter.execution_layer.v1`), `admission_policy: "fail_closed_no_downgrade"`, and `fallback_to_weaker: false`.
  - `POST /api/v1/workstation/workloads` enforces `EvaluateAdapterAdmission`, returning `403 isolation_boundary_denied` (`fallback_occurred: false`) when a requested stronger profile is unavailable; `DELETE /api/v1/workstation/workloads/{id}` and `POST /api/v1/workstation/workloads/{id}/revoke` return `cleanup_verified` and `workload.cleanup_report`.

## Wave 1 CLI Query, Diff Continuation, Lantern Replay & Release Parity Contracts (#112, #20, #2, #8, #9)

- **`darkmatter query` CLI contract (`cmd/darkmatter/query.go`, `docs/cli-and-troubleshooting.md`):** Accepts `--repo <path>` or `--fixture`, `--rev <sha>`, `--view summary|components|dependencies|governance|proofs|all`, `--component <id>`, `--limit 1..200`, `--require-session`, and `--session-file <path>`. Emits `darkmatter.local_query.v1` JSON (`read_only: true`, `source_mode`, `fixture`, `repository`, `revision`, `session`, `evidence: { status: missing|incomplete|complete, ... }`, `bounds`, and requested collections) strictly on `stdout`, diagnostics strictly on `stderr`, and exit codes `0` (ok), `1` (read error), `2` (invalid input), `3` (ambiguous revision), `4` (not found), `5` (unauthenticated).
- **Diff continuation & identity contract (`internal/manifold/workspace_inspect.go`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_planar.js`):** `WorkspaceDiffResponse` emits `hunk` and `next_offset` alongside `repo_id`, `repository`, `sha`, `tree_sha`, `parent_sha`, `parents`, `comparison`, `path`, `offset`, `old_line`, `new_line`, `old_path`, `new_path`, `total_lines`, `truncated`, `limit`, and `diff`. Ambiguous commit or parent abbreviations return `ErrWorkspaceAmbiguousRevision` -> HTTP `409 ambiguous_revision`. `renderDiffContent` exposes `[data-diff-action="copy-citation"]`, `[data-diff-rename]`, `[data-diff-files="true"]`, and `.source-diff-file-pill`.
- **Lantern Audio replay contract (`tests/engineering/replay-lantern.mjs`, `tests/engineering/lantern-audio-expected.json`):** Single command `node tests/engineering/replay-lantern.mjs` emits `darkmatter.lantern_replay.v1` and asserts parity with `lantern-audio-expected.json` across seeds `1` and `2`, reordered repositories, unrelated commits, 48 kHz impulse intervals, and the wrong-pause-rule negative control.
- **Release parity contract (`scripts/build-release.sh`):** Exposes `--verify-archive <path> [--manifest <path>] [--os darwin|linux]` and emits `homebrew_formula_parity`, `qualified_surfaces`, `lifecycle`, and `archive.tar_list_sha256` inside `release-manifest.json` (`darkmatter.release.v1`).

## Source Read Diagnostics & Pinned Recovery Contracts (#135)

- **HTTP diagnostic envelope (`internal/server/source_diagnostics.go`, `internal/server/workspace_handlers.go`, `internal/server/server.go`):** Source/git/diff/component-detail/SDLC responses emit `X-Darkmatter-Correlation-Id`, and error responses preserve `error` + `message` alongside `correlation_id` and `diagnostic` (`classification: unavailable | inaccessible | not_found | invalid_input | partial`, `request_class`, `repo`, `ref`, `resource`, `http_status`, `correlation_id`, `retryable`, `existence_redacted`). Hosted `401`/`403` denials redact `repo`, `ref`, and `resource` with `existence_redacted: true`.
- **Frontend source-read exports (`web/morphogenesis/workspace_substrate.js`, re-exported by `web/darkmatter-ui.js`):** Exports `SOURCE_READ_CLASSIFICATIONS`, `classifySourceReadError(errOrPayload, context)`, `executeBoundedSourceRead(fn, options)`, and `WorkspaceStore` scope-token methods (`setAccountScope`, `bumpSourceScope`, `captureSourceScopeToken`, `isSourceScopeCurrent`).
- **Source planar DOM contracts (`web/morphogenesis/workspace_planar.js`):** Marks preserved rendered source with `[data-source-stale="true"]` and `.source-stale-banner` on recoverable refresh failures, and renders `.source-diag-meta`, `.source-pinned-context`, and `.source-recovery-actions` in `renderReaderError` without unintended branch, account, or sign-in mutations.
- **Automated replay verification (`internal/server/source_diagnostics_135_test.go`, `web/darkmatter-ui.test.mjs`):** Independently replays valid `200` (fixture content and line identity), missing revision (`404`), `404`/`422`, timeout (`504`), rate limit (`429`), revoked access (`401`/`403`), and late/out-of-order response across local and hosted paths (fresh and warm).

## Repository Golden-Key Lifecycle Contracts (`cloud_kms_pq`)

- **Go control-plane constants & models (`internal/controlplane/golden_key.go`, `internal/controlplane/controlplane.go`):**
  - Actions on `DomainCloudKMSPQ` (`cloud_kms_pq`): `ActionIssueGoldenKey` (`issue_golden_key`), `ActionVerifyGoldenKeyTarget` (`verify_golden_key_target`), `ActionRotateGoldenKey` (`rotate_golden_key`), and `ActionRevokeGoldenKey` (`revoke_golden_key`).
  - Protection states: `not_configured | pending_target_verification | protected | revoked | suspended`.
  - Allowlisted signature algorithms: `ed25519` (default), `ecdsa_p256_sha256`, `ed25519+ml-dsa-65` (downgrades refused with `400 GOLDEN_KEY_ALGORITHM_DOWNGRADE`).
  - Non-secret `GoldenKeyStatus` readback exposed under `effective_config.golden_key` for all roles: `scope_id`, `repository_key`, `protection_state`, `active_epoch`, `key_id`, `sig_alg`, `public_key_fingerprint` (`sha256:...`), `public_key_b64`, `target_verified_at`, `epoch_history[]`, and `last_verified_admission`.
  - Error codes: `EPOCH_CONFLICT` (`409`), `idempotency_conflict` (`409`), `GOLDEN_KEY_REVOKED` (`409`), `GOLDEN_KEY_SUSPENDED` (`409`), `GOLDEN_KEY_ALGORITHM_DOWNGRADE` (`400`), `TARGET_VERIFICATION_FAILED` (`412`/`409`), `unsupported_in_air_gap` (`403`), `AAL2_STEP_UP_REQUIRED` (`403`), `ORG_ADMIN_REQUIRED` (`403`), `CONTROL_PLANE_READ_ONLY` (`403`), and `PLAINTEXT_SECRET_FORBIDDEN` (`400`) / `secret_guard_blocked` (`500`).
- **HTTP routes (`internal/server/controlplane_handlers.go`, `internal/server/zero_secret_gate.go`):** Reuses `GET /api/v1/control-plane/manifest`, `GET /api/v1/control-plane/domain/cloud_kms_pq` (optional `?repository_key=...`), and `POST /api/v1/control-plane/domain/cloud_kms_pq` behind `ZeroSecretGate.ServeGated`.
- **Frontend & DOM contracts (`web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/local_http_adapter.js`, `web/morphogenesis/preview_adapter.js`):** Exports `GOLDEN_KEY_PROTECTION_STATES`, `GOLDEN_KEY_SIG_ALGS`, and `GOLDEN_KEY_ACTIONS`. Inside `#drawer-control-plane` (`cloud_kms_pq`), exposes `[data-gk-panel="true"]`, `[data-gk-status-badge="<state>"]`, `[data-gk-readback="true"]`, `[data-gk-fingerprint]`, `[data-gk-copy-fingerprint="true"]`, `[data-gk-key-id]`, `[data-gk-sig-alg]`, `[data-gk-epoch]`, `[data-gk-last-admission]`, `[data-gk-epoch-history="true"]`, `[data-gk-aal2-banner="true"]`, and Org Admin-only `[data-gk-controls="true"]` (`[data-gk-action="issue_golden_key|rotate_golden_key|revoke_golden_key"]`, `[data-gk-revoke-confirm="true"]`, `[data-gk-revoke-reason="true"]`, `[data-gk-confirm-revoke="true"]`).
- **Automated proof:** `internal/controlplane/golden_key_test.go`, `internal/server/golden_key_handlers_test.go`, `web/morphogenesis/workspace_controlplane.test.mjs`, `web/morphogenesis/shared_release_conformance.test.mjs`, and `web/darkmatter-ui.test.mjs`.

## Verification Evidence Projection (#134) & Brand Asset Contracts

- **Classic UI Verification Projection API (`web/darkmatter-ui.js`, exposed on `globalThis.Darkmatter`):** Exports `VERIFICATION_EVIDENCE_PROJECTION_SCHEMA` (`darkmatter.verification_evidence_projection.v1`), `VERIFICATION_EVIDENCE_STATES` (`known_good | bounded_observed | conditional | failed | missing | stale | not_executed | unsupported | incomplete`), `VERIFICATION_EVIDENCE_STATE_META`, `projectVerificationEvidenceRecord(record, source, options)`, and `projectVerificationEvidenceBatch(records, source, options)` returning read-only projections (`read_only: true`, `grants_readiness: false`, `coverage_percent: null` whenever incomplete/unknown).
- **DOM Contracts (`web/darkmatter-ui.js`, `web/darkmatter-ui.css`):** Proof cards (`.dm-evidence-record`), constellation bindings (`[data-binding-id]`), and inspector readback grids (`.dm-evidence-fields`) expose `data-verification-state="<state>"`, `[data-assurance-state="<state>"]`, `[data-evidence-coverage-scope]`, `[data-evidence-conditions]`, and `[data-evidence-uncertainty]`. Topbar `.dm-brand-mark` renders decorative `aria-hidden="true"` Electric Blue diamond `.brand-glyph` with zero text monogram.
- **Spatial Workspace & Go Snapshot Contracts (`web/morphogenesis/workspace_substrate.js`, `internal/snapshot/snapshot.go`, `internal/snapshot/constellation.go`):** `evaluateVerificationApplicability` accepts optional `assuranceClass`, `coverageScope`, `conditions`, `assumptions`, `limitations`, `uncertainty`, `incomplete`, and `revoked`, exposing `assurance_state`, `universal_proof`, `coverage_scope`, `conditions`, `limitations`, and `coverage_percent: null` for `incomplete`. `NormalizeProofRecord` and `Proof.IsCurrentVerified()` fail closed for `revoked`, `not_executed`, `conditional`, and `bounded_observed` records.
- **Brand Banner & Qualification Artifacts:** `scripts/render-brand-banner.py` (`--logo`, `--mark`, `--site-repo`, `--out`) verifies SHA-256 input digests before writing `docs/images/darkmatter.png`. `web/assurance-projection-134.test.mjs`, `internal/snapshot/snapshot_test.go` (`TestNormalizeProofRecordAssuranceStates134`), `docs/qualification/assurance-presentation-134.md`, and `docs/qualification/assurance-presentation-134.json` verify expected-vs-observed parity and display-path latency budgets across all 9 verification states.

## AI-Native Workstation HTTP/WebSocket, Native Host & Frontend Contracts (#115-#129, #112)

- **Loopback Workstation & Terminal API (`internal/server/workstation_handlers.go`):**
  - `POST /api/v1/workstation/session`: mints per-process `X-Darkmatter-Workstation-Token` and reports `capabilities` (`terminal_enabled`, `read_only`, `air_gap`, `remote_view`, `grants_governed_proof: false`, `terminal_emulator: "@xterm/xterm@6.0.0"`, `escape_mediation_active: true`). Denied on cross-origin, cross-site, or remote-view requests.
  - `GET/POST /api/v1/terminal/sessions`, `GET/DELETE /api/v1/terminal/sessions/{id}`, `POST /api/v1/terminal/sessions/{id}/resize`, `POST /api/v1/terminal/sessions/{id}/ticket`, `GET /api/v1/terminal/sessions/{id}/ws?ticket=...`: authenticated loopback-only real PTY lifecycle (`darkmatter.terminal_session.v1`); fail-closed `403` in read-only, fixture, snapshot, remote-view, cross-origin, symlink-escape, or unauthorized-repo paths.
  - `GET/PUT/DELETE /api/v1/workstation/journal` (`darkmatter.workspace_journal.v1`), `GET/POST/DELETE /api/v1/workstation/workloads` (`darkmatter.workload.v1`), `GET/POST /api/v1/workstation/resources` (`darkmatter.workstation_resources.v1`), `GET /api/v1/workstation/runtime-adapters` (`darkmatter.runtime_adapters.v1`), and `GET/POST /api/v1/workstation/friction` (`darkmatter.dogfood_friction.v1`).
- **Native macOS Host Bridge (`desktop/macos/DarkmatterApp.swift`):** Registers `isolatedBrowser` main-frame-only loopback `WKScriptMessageHandler` (`openTab`, `navigate`, `activateTab`, `closeTab`, `back`, `forward`, `reload`, `find`, `setBounds`, `setVisible`, `openExternal`, `clearData`) guarded by `IsolatedBrowserPolicy.evaluate` and `Ctrl+Shift+Esc` host escape focus restoration (`desktop/macos/test-security.sh`).
- **Release Parity Contract (`scripts/build-release.sh`, `desktop/macos/build-app.sh`):** Produces `darkmatter_<ver>_darwin_arm64.tar.gz` containing `darkmatter`, `Darkmatter.app/`, `THIRD_PARTY_NOTICES.md`, and `LICENSE`, verified by `verify_archive_parity` (`tar -tzf`), plus `release-manifest.json` (`darkmatter.release.v1`) and `SHA256SUMS`.
- **Frontend Workstation Exports (`web/morphogenesis/workspace_shell.js` & `workstation_*.js`, `terminal_surface.js`, `browser_surface.js`):** Exports `createComposableWorkspaceController`, `createModalCommandSystem`, `buildDisambiguatedTargetHints`, `createWorkstationPerfMonitor`, `createVisibilityRenderScheduler`, `createTerminalSurfaceController`, `classifyBrowserNavigationUrl`, and `createIsolatedBrowserController`; serves vendored `/vendor/xterm/{xterm.mjs,addon-fit.mjs,xterm.css}` under `StrictCSP` (`web/embed.go`).
- **Qualification & Regression Proof:** `internal/eval/workstation_baseline_test.go`, `internal/bundle/release_parity_test.go`, `internal/terminal/terminal_test.go`, `internal/workstation/workstation_test.go`, `internal/server/workstation_security_test.go`, `desktop/macos/test-security.sh`, `web/morphogenesis/workstation_{shell,commands,perf}.test.mjs`, `web/morphogenesis/terminal_browser_surface.test.mjs`, `scripts/workstation-baseline.mjs`, and `scripts/workstation-e2e-qualify.mjs`.

## Observatory Typography, Surface & Tactile Craft Tokens

- **Spatial Workspace & Superstructure CSS contracts (`web/morphogenesis/workspace.css`, `web/morphogenesis/superstructure.css`, `web/standalone.css`):** Exposes `--obsidian-void`, `--brand-blue`, `--brand-blue-hi`, `--brand-blue-soft`, `--brand-blue-border`, `--specular-top`, `--specular-top-strong`, `--recess-shadow`, `--ease-out-expo` (`cubic-bezier(0.23, 1, 0.32, 1)`), and explicit aliases `--border-subtle`, `--text-primary`, `--surface-1` across dark (`#070b13` / `#0d1526` / `#131e34`) and light (`#f8f6f0` / `#fcfbf7`) themes. Enforces `font-synthesis: none`, `text-wrap: balance` on headings, `text-wrap: pretty` on prose/guidance copy, `font-variant-numeric: tabular-nums` + `"tnum" 1` on metrics/SHAs/line numbers/badges/pricing, origin-aware `@keyframes dm-ws-popover-in` / `dm-ws-popover-up` / `dm-ws-drawer-in` / `dm-ws-modal-in`, and `:active { transform: scale(0.97); }` on primary interactive controls.
- **Classic UI CSS contracts (`web/darkmatter-ui.css`):** Exposes `--dm-obsidian-void`, `--dm-brand-blue`, `--dm-brand-blue-hi`, `--dm-accent`, `--dm-accent-soft`, `--dm-accent-border`, `--dm-focus-ring-soft`, `--dm-specular-top`, `--dm-recess-shadow`, `--dm-ease-out-expo`, and explicit aliases `--border-subtle` / `--dm-muted`. Suppresses decorative `.dm-cockpit-panel-num` (`01`/`02`/`03`) badges while preserving all existing DOM selectors, `data-*` hooks, and accessibility roles.

## Experiential Motion Core & Unified Copy-Bar Interfaces

- **Motion primitives (`web/morphogenesis/workspace_substrate.js`, re-exported by `web/darkmatter-ui.js` & `globalThis.Darkmatter`):** Exports `EXPERIENTIAL_MOTION_SCHEMA` (`darkmatter.experiential_motion.v1`), `SPRING_PRESETS`, `prefersReducedMotion(win)`, `stepSpring(state, dtSeconds, config)`, `createSpringValue(initialValue, config, env)`, `createSpringGroup(initialValues, config, env)`, `createGlidingPillController(options)`, `installAffectiveSurfaceDelegation(rootEl, options)`, `triggerSpringReveal(el, options)`, and `createKineticPulseController(options)`.
- **Machined copy-bar contract (`web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace.css`, `web/darkmatter-ui.css`):** Exports `tokenizeCopySnippet(text, kind)` (`command | sha | path | receipt | prompt`), `copyTextWithFallback(text, env)` (async `navigator.clipboard.writeText` with read-only temporary `<textarea>` + `document.execCommand('copy')` fallback and cleanup), and `createMachinedCopyBar(options)` producing `[data-dl-copybar="<kind>"]`, `[data-dl-copybar-btn="true"]`, `[data-copied="true|false"]`, `[aria-live="polite"]` status updates, spring-morphed SVG clipboard/checkmark icons (`--dl-check-p`), and `el.dlCopyBar` programmatic API (`copy`, `reset`, `setText`, `destroy`, `isCopied`, `isRunning`).
- **DOM & CSS surface hooks:** Gliding indicators inject `[data-dl-glide-indicator="true"]` inside `.dl-glide-host` / `.dl-glide-ready` tab containers; delegated affective surfaces toggle `[data-dl-affective-active="true"]` with `--dl-mx`, `--dl-my`, and `--dl-glow`; drawer reveals toggle `.dl-spring-revealing` while active; Classic Manifold SVG mounts transient `.dm-mf-pulses-layer` overlays that clear on settle. All existing `data-perspective-action`, `data-cmdk-action`, `data-cp-copy-snippet`, `data-ch-copy-ref`, and `data-amnion-action` selectors and transient-repository copy guards remain unchanged.

## Cross-Harness Execution Inspection (#130) & Architectural Asset Contracts

- **Loopback & Remote-Scoped HTTP Route (`internal/server/cross_harness_handlers.go`, `internal/server/server.go`):** `GET/HEAD /api/v1/sessions/cross-harness` accepts `repo`, `opt_in`/`consent` (`true|false`, defaulting `false`), `rev`/`revision`, `session_id`, `harness`, `provider`, `model`, `task_id`, `q`, `account`, `limit` (`1..500`), and `offset`. Returns `darkmatter.cross_harness_sessions.v1` with `read_only: true`, `invariants` (`grants_authority: false`, `external_observations_authorize_work: false`, `raw_conversations_omitted: true`, `hidden_reasoning_omitted: true`, `activity_equals_verification: false`, `zero_secret_gate: true`, `no_always_on_collector: true`), `supported_adapters` (`pincher.observation.v1`, `amnion.projection.v1`, `decapod.ledger.v1`), separate `source_gaps` and `authority_evidence_gaps`, and bounded `sessions[]` with `stable_ref` (`dm-ref:v1:...`), `usage`, `verification`, `outcome_projection` (`requested_accepted_observed_work`, `actual_resource_consumption` with `cost_class`, `attempts[]`, `aggregate`, and suppressed `cost_per_outcome`, `independently_qualified_completion` with `unrun_checks`, `unresolved_predicates`, `unrelated_receipts`, and `late_corrections`, and `published_outcome`), `window`, and `spans[]`.
- **Frontend & Adapter Contracts (`web/darkmatter-ui.js`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`, `web/morphogenesis/local_http_adapter.js`, `web/standalone.js`):** Exposes `fetchCrossHarnessSessions`, `CROSS_HARNESS_INSPECTION_SCHEMA`, `CROSS_HARNESS_SPAN_KINDS`, `CROSS_HARNESS_METRIC_QUALITIES`, `CROSS_HARNESS_COST_BASES`, `CROSS_HARNESS_READONLY_GUARD`, `buildRedactedStableRef`, `buildCrossHarnessCausalTree`, `projectCrossHarnessExecution`, `buildSynthetic25kCrossHarnessFixture`, `renderCrossHarnessExecutionPanel`, and Work view controls (`[data-work-view="execution"]`, `[data-cross-harness-work="true"]`, `[data-ch-opt-in-toggle="true"]`, `[data-ch-mode="chronological|waterfall"]`, `[data-ch-copy-ref="true"]`, `[data-ch-return-selection="true"]`, `[data-ch-activity-boundary="true"]`, `[data-ch-verification-boundary="true"]`, `[data-ch-outcome-columns="true"]`, `[data-ch-col="work|resources|completion|published"]`, `[data-ch-cost-per-outcome-suppressed="true"]`).
- **Embedded Obsidian Plate Asset (`web/embed.go`, `internal/server/server.go`):** Serves `web/assets/obsidian-fluted-plate.jpg` at `GET /assets/obsidian-fluted-plate.jpg` (`image/jpeg`, `StrictCSP`).
- **Automated Verification (`internal/server/cross_harness_handlers_test.go`, `internal/eval/scale_budget_test.go`, `web/darkmatter-ui.test.mjs`):** Qualifies two real supported harnesses, all 6 adverse controls on a single pinned task (`TestCrossHarnessPinnedTaskSixAdverseControls` + `#130 Outcome, resource, and proof inspection`), 25,000-event active slice virtualization & scale budgets, duplicates, lost/late spans, unbound external sessions, retries, revision mismatch, offline/stale sources, wrong account/repo, revoked scope, malicious XSS, cyclic parent refs, secret omission & `ZeroSecretGate` blocking, and obsidian-vermilion CSS craft invariants.

## Work View Intervention & Progress Inspection (#113) and Live Authorization Qualification (#80)

- **`web/darkmatter-ui.js`**: Exports `WORK_INSPECTION_SCHEMA` (`darkmatter.work_inspection.v1`), `WORK_INTERVENTION_CATEGORIES` (`required_authority`, `required_clarification`, `avoidable_repair`, `unknown_cause`), and `projectWorkInspection(snapshot, options)` (also exposed on `globalThis.Darkmatter`), wired directly into `renderWorkLens` via `renderWorkInspectionStrip` (`[data-work-inspection="true"]`, `data-read-only="true"`, `data-authority-boundary="observation_only_not_delegation"`). Replayed across all 6 synthetic cases (unattended completion, repeated failure without changed inputs, necessary human authority, unneeded repeated instruction, resumed attempt after crash, and agent claiming done while publication remains pending) plus stale, partial, and revoked negative controls in `web/darkmatter-ui.test.mjs`.
- **`internal/server/server.go`, `internal/server/remote_view.go`, `internal/server/ownership_delegation_80_test.go`**: Enforces principal-scoped `activeProvider` on `/api/manifold/source-revision` and `/api/v1/manifold/source-revision` and adds missing single-repo search/graph/export/history routes to `isSingleRepoObservationRoute`, verified end-to-end by `TestAuthorizedOwnershipContextAndSpatialDelegationQualification`.

## Knowledge Inspection (#96), Fleet Activity (#81) & Ask Amnion Shipped Briefing (#97) Contracts

- **`web/morphogenesis/workspace_substrate.js`**: Exports `KNOWLEDGE_INSPECTION_SCHEMA` (`darkmatter.knowledge_inspection.v1`), `KNOWLEDGE_LINK_KINDS`, `KNOWLEDGE_COVERAGE_STATES`, `KNOWLEDGE_PATTERN_KINDS`, `KNOWLEDGE_INSPECTION_INTERACTION_LIMITS`, `isKnowledgeRecordAuthorized`, `projectKnowledgePatterns`, `projectDecisionKnowledgeInspection`, `buildAuthorizedKnowledgeSearchHints`, `FLEET_ACTIVITY_INSPECTION_SCHEMA` (`darkmatter.fleet_activity_inspection.v1`), `FLEET_ACTIVITY_CATEGORIES`, `FLEET_TELEMETRY_QUALITIES`, `FLEET_OUTCOME_STATES`, `FLEET_ACTIVITY_READONLY_GUARD`, `isFleetRecordAuthorized`, `classifyFleetActivityCategory`, `projectFleetActivityInspection`, `drillDownFleetOutcome`, `buildSyntheticHighVolumeFleetFixture`, `AMNION_SHIPPED_INSPECTION_SCHEMA` (`darkmatter.amnion_shipped_inspection.v1`), `DELIVERY_STAGE_STATES`, `ATTENTION_CLASSES`, `AMNION_SHIPPED_READONLY_GUARD`, `wrapHistoricalInstructionAsData`, `projectAmnionShippedBriefing`, and `buildAuthorizedShippedSearchHints`.
- **`web/morphogenesis/workspace_amnion.js` & `web/morphogenesis/workspace_shell.js`**: Exports `createAmnionFocusReturnController`, `formatShippedBriefingText`, `renderKnowledgeInspectionSection`, `renderFleetActivityInspectionPanel`, and `renderAmnionShippedBriefingPanel`, and routes `#81` fleet activity, `#97` shipped/unverified/human-attention questions, and `focus`/`return` commands through `executeAmnionDirective` without requiring voice.
- **Automated qualification (`web/morphogenesis/workspace_knowledge_inspection_96.test.mjs`, `web/morphogenesis/workspace_fleet_activity_81.test.mjs`, `web/morphogenesis/workspace_amnion_shipped_97.test.mjs`, `web/darkmatter-ui.test.mjs`)**: Verifies decision knowledge inspection & support-gated patterns, the 4,000-commit synthetic day, multi-harness/session/worktree/revision attribution, duplicate branches, failed checks, post-merge regressions, missing deployment data, revoked access zero-leakage, historical-instructions-as-data, keyboard/text focus-return without voice, and shared-release confidentiality conformance.

## Trajectory Decision Replay Interfaces (#47)

- **`web/morphogenesis/workspace_substrate.js`**: Exports `TRAJECTORY_REPLAY_SCHEMA`, `TRAJECTORY_LINK_KINDS` (`recorded_observation`, `inferred_link`), `TRAJECTORY_EVIDENCE_STATES` (`supported`, `missing`, `disputed`, `partial`, `withheld`), `createSyntheticEvidenceChangeFixture()`, `evaluateDecisionEvidenceReview(event, context)`, and `createTrajectoryReplayController(trajectory, options)` (`stepNext`, `stepPrev`, `scrubTo`, `scrubToStart`, `scrubToEnd`, `selectEvent`, `toggleCurrentDetails`, `selectModule`, `saveSelectionBookmark`, `setRevision`, `toggleRevision`, `returnToPriorSelection`, `compareRevisions`, `executeRecordedAction`, `handleKeyDown`, `clearPrivateState`, `subscribe`).
- **`web/morphogenesis/workspace_shell.js`**: Exports `mountTrajectoryReplayPanel({ container, controller, doc, onHighlightModules, onClose })` and exposes `openTrajectoryReplay(trajectory, opts)` and `getTrajectoryReplayState()` on the mounted workspace API.
- **Regression & qualification tests**: `web/morphogenesis/workspace_trajectory_replay_47.test.mjs` and `web/darkmatter-ui.test.mjs` verify step-by-step replay, module highlighting, scrub-to-start, recorded-vs-inferred distinction, read-only non-execution, `"review suggested"` scoping (explicit dependency only), revision switching and exact prior-selection return, keyboard navigation, offline zero-network operation, missing/disputed/partial uncertainty, zero hidden identifiers/counts, and signed observation non-authorization.

## Discovery Diagnostics, bfcache Lifecycle, Adapter Transport, Refresh Validation & Amnion Error Contracts (#102-#107)

- **Local discovery contract (`internal/snapshot/discovery.go`, `internal/server/server.go`, `web/darkmatter-ui.js`, `web/morphogenesis/workspace_shell.js`):** Local `/api/v1/repositories`, `/api/v1/horizon`, `/api/v1/health`, `/api/v1/snapshot`, `/api/v1/activity`, and `/api/codebase/v1/ecosystem` include optional `discovery` (`status: ready | empty | missing_root | unreadable_root | partial_error`, `scanned_paths`, `roots`, `discovered_count`, `issue_count`, `issues`, `summary`, `recovery: { read_only, auto_initialize, auto_upload, choose_folder_hint, explicit_repo_hint, explicit_repo_cmd }`). Remote endpoints strip `discovery` and host paths.
- **Desktop bfcache lifecycle (`web/morphogenesis/renderer.js`):** Exports `createDesktopSuperstructureLifecycle` and `bootDesktopSuperstructure` with `pagehide`/`pageshow` (`persisted: true`) clean unmount and revalidated single-instance remount.
- **Local workspace HTTP adapter (`web/morphogenesis/local_http_adapter.js`, `web/amnion-ui.js`):** `createLocalHttpAdapter({ fetchImpl })` routes all requests (including `evaluateReasoning`, programs, investigations, and Amnion via `createAmnionAdapter({ fetchImpl })`) exclusively through `fetchImpl`; `refreshSDLC` enforces strict `AggregatedObservation` validation and returns `{ ok: false, code, stale: true, retryable: true, last_observed_at, observation }` on malformed payloads; Amnion methods return structured redacted errors (`category: session_expired | provider_rejected | service_unavailable | unknown_dispatch_outcome`, `auto_retry_safe`) instead of `null`; `web/amnion-ui.js` exposes `redactAmnionSensitiveText`, `ensureSession`, and `clearSession`.
- **Race-safe investigation reopen (`web/morphogenesis/superstructure_controller.js`):** `reopenSavedInvestigation` cancels superseded requests across `invApi.reopen`, `switchRepository`, mesh reload, and reasoning application, ensuring the latest authorized investigation retains repository, revision, ribbon, URL hash, and focus.

## Product Documentation Publication Interface (`docs/docs.json`, `#98`)

Repository-owned user documentation lives under `docs/` (`docs/index.md`, `docs/getting-started.md`, `docs/first-investigation.md`, `docs/views-and-navigation.md`, `docs/amnion-and-tui.md`, `docs/teams-and-darkmatter-pro.md`, `docs/architecture.md`, `docs/cli-and-troubleshooting.md`, reusing `docs/images/*`) and is indexed by `docs/docs.json` (`schema_version: "1.0.0"`, `route_base: "/docs/darkmatter/"`) for reproducible publication by `DecapodLabs/decapodlabs.github.io` at `https://decapodlabs.ai/docs/darkmatter/`. `docs/first-investigation.md` walks first-time visitors from public fixtures (`Observatory Core (Preview)` and `--fixture`) to commit- and proof-level evidence, documents how incomplete/unverified evidence appears without fabricating proof, contrasts the demo with opening a single local repository, links to the Decapod historical walkthrough (`DecapodLabs/decapod#2619` / `/docs/decapod/`), and explicitly distinguishes verified `main` controls from tracked in-progress work (`#81`, `#97`, `DecapodLabs/decapodlabs.github.io#274`). User-facing documentation is strictly separated from `.decapod/managed/specs/` and never links to `.decapod/managed/specs/`.

## Local GitHub Account Routes (`internal/cloudaccount`, `internal/server/cloud_account_handlers.go`)

- `POST /api/v1/cloud/login` (when `CloudConnector.Account` is configured): starts an OAuth PKCE (S256) authorization at `https://api.decapodlabs.ai/auth/v1/authorize?provider=github&scopes=repo` with `redirect_to=https://decapodlabs.ai/darkmatter/?dm_local=<port>.<state>`; returns `{status:"started", authorize_url, opened_by_host, notice}`. The host opens only URLs with the `https://api.decapodlabs.ai/auth/v1/authorize?` prefix (`DARKMATTER_DISABLE_HOST_BROWSER=1` disables this for headless runs).
- `GET /api/v1/cloud/auth/callback?code&state` (or `error`): the hosted page forwards here; the single-use, 10-minute state selects the in-memory verifier, the code is exchanged at `/auth/v1/token?grant_type=pkce`, and a script-free HTML page (CSP `default-src 'none'`) reports the outcome. Guarded by `loopback.NavigationRejection` (GET top-level document navigations to a loopback Host, no Origin); every other cloud route keeps `loopback.RequestRejection`.
- `GET /api/v1/cloud/account` (local-only status, no CLI), `POST /api/v1/cloud/account/sync`, `POST /api/v1/cloud/account/logout`, `GET /api/v1/cloud/account/avatar` (same-origin proxy limited to `avatars.githubusercontent.com`, 512 KiB, image types only). `GET /api/v1/cloud/status` merges `account_session`, `account`, `account_name`, `account_avatar_url`, `account_sync`.
- Profile sync calls `POST https://api.decapodlabs.ai/functions/v1/decapod-onboarding/darkmatter-profile-sync` with `{version:1, surface:"local_desktop", client_version, github_token, imported_repositories}`; 404/`unsupported_operation` is reported honestly as `pending_service` and retried after 10 minutes; successful syncs repeat every 24 hours.
- Frontend (`web/morphogenesis/workspace_shell.js`, `local_http_adapter.js`): `fetchCloudAccount`, `syncCloudAccount`, `signOutCloudAccount`; the Account settings card shows identity, sync summary, **Sync now** and **Sign out**; sessions restore on launch; a 5-minute watch completes the UI after the browser round trip.

## Precision UX Craft Tokens, Overlays & Regression Harness (#88-#93)

- **`web/morphogenesis/workspace.css`**: Exposes semantic control-state custom properties (`--on-accent`, `--accent-text`, `--focus-ring`, `--focus-ring-soft`, `--control-bg`, `--control-bg-hover`, `--control-h-sm`, `--control-h-md`, `--radius-control`, `--radius-panel`, `--radius-pill`) across both `.workspace-app[data-theme="dark"]` and `[data-theme="light"]`, universal `:focus-visible` outlines, unified `.amnion-mic-trigger` pill styling, balanced top-level `.dm-account-pop-*`, `.dm-appearance-*`, and `.dm-settings-modal` rules, `padding-top: 64px` topbar clearance on `.dm-render-fallback`, and `@media (max-width: 680px)` / `(max-width: 520px)` narrow-viewport rules.
- **`web/darkmatter-ui.test.mjs`**: Permanent `#88-#93` regression test asserting CSS brace balance across all 4 stylesheets, zero `U+2014` em-dashes, dual-theme semantic tokens, WCAG AA contrast tokens, universal `:focus-visible`, top-level Settings/Appearance rules, and narrow-viewport restraint.
- **`scripts/ux-craft-qualify.mjs`**: Reproducible headless-Chrome CDP visual baseline and computed-style DOM audit runner against deterministic `-fixture` loopback servers.

## Packaged Runtime Pins Contract (#77)

- **`scripts/check-runtime-freshness.sh`**: Enforces exact semver + 40-char commit SHA pins for `PINCHER_VERSION=0.5.0`, `AMNION_VERSION=0.4.1`, and `DECAPOD_VERSION=0.196.1` (exiting `0` with `status: "ok"` when fresh, or `2` with `status: "blocked"` on drift/unqualified refs).

## Estate-Level Amnion Dispatch Contract (#76)

- **`POST /api/amnion/v1/dispatch` (`internal/amnionbridge/routing.go`)**: Accepts optional `repo` (empty = All Workspaces estate scope), `selected_repo`, `scope_granularity` (`estate | org | repo | component | line | multi`), `spatial_context`, `submitted_context`, and `pinned_context`. Returns `202 Accepted` with `status` (`submitted | offline`), `outcome_kind` (`execution | inquiry | clarification | blocked | denied | empty_inventory | disconnected`), `selected_repo`, `scope_granularity`, `authorized_inventory`, `intent`, `envelope`, and `pincher_connected`. Explicit unauthorized `repo` IDs fail closed (`403`/`404`).
- **Regression coverage (`internal/amnionbridge/routing_test.go::TestDispatchEstateLevelWithoutLoadedRepo942`, `web/morphogenesis/workspace_amnion_estate_942.test.mjs`)**: Verifies top-level All Workspaces voice/text dispatch, empty inventory vs disconnected bridge separation, ambiguous estate todo clarification without arbitrary default repos, and unauthorized repo fail-closed denial.

## Mac updates

The Mac app menu offers Check for Updates and Fetch Updates Automatically on eligible installs. The ⓘ guide shows the version, a short change summary and a ⌘+R button that requests native confirmation. Command-R invokes the restart directly. With no update, Command-R reloads. An in-progress check queues one reload. Restart begins a fresh session and does not move drafts, authentication state or the current camera.


## Inbound Contracts
The cmd/darkmatter entrypoint accepts a local repository through `--repo`, a JSON file through `--snapshot` or a synthetic demonstration through `--fixture`. The default listener uses 127.0.0.1:3000. Selecting `--read-only` disables the local action boundary.

## Revision browser and tracked Decapod context endpoints (#17, #18)

`internal/server/server.go` and `internal/server/workspace_handlers.go` expose read-only loopback endpoints wired through `web/morphogenesis/local_http_adapter.js` and `WorkspaceStore` in `web/morphogenesis/workspace_substrate.js`:
- `GET /api/codebase/v1/git/refs` (`fetchGitRefs`, `fetchRepoHead`)
- `GET /api/codebase/v1/git/commits` (`fetchGitCommits`)
- `GET /api/codebase/v1/git/commit` (`fetchGitCommit`; returns HTTP 409 `ambiguous_revision` on ambiguous abbreviations)
- `GET /api/codebase/v1/git/tree` (`fetchGitTree`; browses repository trees including `.decapod/*`)
- `GET /api/codebase/v1/diff` accepts optional `parent=<40-hex>` for multi-parent merge diffs (`comparison: "selected_parent"`)
- `GET /api/codebase/v1/tracked-context` (`fetchTrackedContext`; returns tracked `.decapod/` plan, claims, checkpoints, changed specs, resolved paths at `rev`, diagnostics, `untracked_db_excluded: true`, and `authoritative_for_authorization: false`)

In the shared frontend (`web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace_planar.js`, `web/morphogenesis/workspace.css`), `#estate-rev` is a standalone sibling button of `#btn-estate` that activates `store.openSourceRevision(...)`, while `createSourceView`, `createSpacetimeView`, and `createGovernanceView` surface the consolidated Source revision toolbar, multi-parent merge selector, and tracked `.decapod` historical context card.

## Repository runs in Governance

The Verification column in `web/morphogenesis/workspace_planar.js` compares distinct changed paths with the inspection paths supplied by the local journal. Expand the matching or missing records, checks, assumptions and shortcut warnings to investigate. Counts describe the repository sample even on a narrower slice. The adapter limits each file list to 48 and checks to 24, so absence cannot establish that an action never happened. A passing run cannot upgrade receipt credit.

The card requires a current local repository observation with matching scope and full revision. Historical panes, remote views and source-free adapters do not display these local details. Opening a group performs no new read.

## Camera flight and workspace controls

The shared shell routes WASD, Q/E and arrow or plus/minus zoom controls to the active 3D pane. Holding Shift accelerates movement and Z reduces it. Shift+R restores the starting pose for the same repository, revision, slice, epoch and camera mode. R resets framing. Blur, editing and pointer interaction release held movement. Plain A pans left. Command-A on the canvas opens Amnion while text controls retain Select All.

Press **]** or **[** to highlight a target near the center, then cycle forward or back through projected stars or components. **Enter** opens the highlighted repository or inspects the component. **Esc** dismisses the current overlay or target. In the full-screen Mac app, use **Control + Command + F** to leave full screen. Scroll sideways with two fingers to orbit and vertically to zoom.

The inspector leaves the lower toolbar and guide anchored. Opening a lens keeps its horizontal center throughout the animation. Keyboard help displays the local package build or the hosted release metadata when available. Desktop Settings also shows the native bundle build. These labels require no extra request and convey no account state.

## Unified Darkmatter Pro Discovery & Settings Copy (#78)

- **`web/morphogenesis/workspace_shell.js`**: Toolbar pill (`#btn-pro-discovery-open`) renders `Darkmatter Pro` (`aria-label="See Darkmatter Pro pricing"`); account-menu discovery card (`[data-pro-discovery="card"]`) and Settings -> Darkmatter Pro panel (`[data-pro-panel="true"]`) omit raw `[repo].backend = "darkmatter"` config syntax, use `See Darkmatter Pro pricing` / `Enable Darkmatter Pro for this repo`, use `Observer / Operator seats`, and display authoritative per-seat pricing (`Contributor $50/mo ($552/yr) and Observer / Operator $20/mo ($220.80/yr), per person per repository`).
- **`web/darkmatter-ui.js`**: Local-mode Pro button (`[data-action="cloud-connect"]`) renders `Darkmatter Pro` / `Darkmatter Pro · Connected`, and the modal frames Darkmatter Pro around shared governed repository knowledge and authorized organizational visibility with the same authoritative per-seat pricing and local-only boundary disclosure.

## Desktop settings

The local workspace exposes its rightmost circular user avatar button (`#btn-host-menu`) even without account actions, positioned immediately to the right of the View Guide info button (`#btn-view-guide`) in `.pill-top-right`. Clicking `#btn-host-menu` opens `#popover-host-menu` with identity, `Light` / `Dark` / `System` appearance selection (`[data-appearance-control="popup"]`), one-click `Settings` (`[data-settings-action="open-workspace"]`), `Keyboard shortcuts`, and `Sign out` (or opens Settings directly when `adapter.openSettingsOnAvatarClick === true`). DarkmatterApp.swift sends the Settings menu command (Command-comma) to the visible workspace through `darkmatter:settings`, opening the 4-section Settings workspace (`#settings-backdrop` / `#settings-modal`: `account`, `appearance`, `workspace`, `billing`). Escape returns focus to `#btn-host-menu`. No account state is inferred from local repositories, and opening the popup or Settings triggers zero unsolicited billing or cloud network calls. `mountWorkspace` exposes `openSettings(open, tab)` and `setThemePreference(pref)` alongside `openHostMenu(open)` and `setTheme(theme)`. The native folder picker remembers a single project parent in Application Support. A normal launch scans its immediate children. Explicit source arguments take precedence. The web view can request the picker from the local main frame but cannot supply or receive the path. Hosted adapters retain control of their settings and sign-in surfaces.

## Terminal workspace

`darkmatter tui` uses Bubble Tea and Lip Gloss in `internal/tui/screen.go` when both input and output are terminals. The six views reuse the read-only snapshot projection. Arrow keys change the view and selected record. The slash key filters the current view. Enter opens the evidence inspector and Escape returns to the same row. A narrow terminal switches from split panes to a single pane. Quitting and interrupting must restore the terminal. The `--once` flag keeps deterministic output for scripts without starting an interactive session.

## Outbound Dependencies
web/embed.go packages the interface. Local Git and SQLite readers inspect the selected checkout. Optional remote views require explicit configuration and independent service authorization.

## Initial workspace

On an ordinary desktop or hosted launch, `mountWorkspace` in `web/morphogenesis/workspace_shell.js` renders All Workspaces using the available constellation. Zero repositories is an empty view. One repository still has a galaxy and a route back to it. The renderer can be ready before an individual mesh is loaded. Explicit repository and saved perspective destinations retain their own navigation. A list of checkouts never establishes account identity or shared access.

## Temporary workspaces
In web/morphogenesis/workspace_shell.js, a transientRepository flag on the adapter or its capabilities prevents perspective link creation, copying and bookmarking. Check the current capability again when an action runs, including inside an already open menu. Persistent views retain link support.

## Data Ownership
The user retains the repository and local database. The client owns display state. Server-side grants remain with the issuing service. Shared URLs must not embed credentials or grant authority.

## Failure Semantics
Show a missing checkout, unavailable snapshot or denied remote operation without switching silently to a different repository. A failed read must never appear as a passing proof.

## Dependency coverage in overview projections

The optional `dependency_coverage` field describes recorded dependency edges for the selected commit and Git tree. The recorded count covers the extracted graph before output limits. The emitted count covers only edges carried in the overview. The client distinguishes partial, unavailable and unsupported extraction from a completed scan with no recorded dependency. A missing field from an older producer is not evidence of a complete scan.

## Spatial component inspection

A spatial pane can move and rotate a component for inspection with Option-drag and Shift-Option-drag. Option-scroll brings a selected form closer or pushes it away. The focused mesh also accepts Option-arrow keys and Option-Page Up or Page Down for depth. Shift adds rotation and Option-Backspace returns a selected component to its place. The original layout, architectural edges, and all engineering state remain authoritative. A tether connects a displaced visualization to its observed anchor.

Inspection frames in `web/morphogenesis/workspace_substrate.js` belong to a repository, full Git revision, slice and component. Restore a frame only when all four still match.

## Evidence, Reassessment, and Custody Interfaces (#14, #15, #16)

- `projectEvidenceAddressableOutcome` accepts optional `repoId` and `attemptId` scopes alongside `revisionSha` and returns order-independent `evidence_status` (distinguishing `current_verified`, `failed_evidence`, `stale_evidence`, `missing_evidence`, `inaccessible_evidence`, `contradicted`, and `unresolved_references`) and `current_verified_proof` (#15).
- `projectInstitutionalLearningApplicability` exposes `relevance_status` separately from `support_status`, `current_verified_support`, and `support_outcome` (#15).
- `projectRuleChangeReassessment` and `governanceTruth.decisionImpact` expose side-by-side original decisions, adopted rules, pending proposals, fresh checks, and per-item `reassessment_status` (`needs_recheck_changed_requirement`, `valid_under_adopted_rule`, `rechecked_under_adopted_rule`, `unknown`, `inaccessible`), rendered in `web/morphogenesis/workspace_shell.js` (#16).
- `governanceTruth.actionWitnesses` and `governanceTruth.requestDedupes` keep authorized witnesses separate from dedupe acknowledgements across `internal/scene/adapter.go`, `workspace_substrate.js`, and `workspace_shell.js`; `resolveCustodyNavigationTarget`, `WorkspaceStore.beginCustodyVisit`, and `returnFromCustodyVisit` enforce exact hunk identity and cancel stale visit replies on return (#14).

## Darkmatter Pro Enrollment and Backend Activation Interfaces (#52, #29)

- `GET /api/v1/cloud/status` (`internal/server/cloud_connect.go`, blocked in `AirGapMode`) returns `repo_backend`, `repo_backend_is_cloud`, `detected_repo`, `enrolled_repos`, and `detected_repo_enrolled` alongside verified sign-in status.
- `POST /api/v1/cloud/init-backend` (`internal/server/cloud_connect.go`, loopback-guarded and blocked in `AirGapMode`) accepts `{ "repository": "owner/repo", "confirm": true }`, refuses `403 entitlement_unverified` unless `decapod cloud status` and `decapod cloud projects` confirm active entitlement matching the local repository remote, and runs `decapod init --backend darkmatter` before returning `{ "ok": true, "backend": "darkmatter", "repository", "verified_entitlement": true }`.
- `POST /api/v1/cloud/login` and `POST /api/v1/cloud/billing` sanitize returned external URLs through `sanitizePortalURL`.
- `web/morphogenesis/local_http_adapter.js` exposes `fetchCloudStatus`, `startCloudLogin`, `openCloudBillingPortal`, and `initCloudBackend`; `web/morphogenesis/workspace_shell.js` exports `isAllowedDarkmatterExternalUrl`, `validateDarkmatterProSeatPlan`, `buildDarkmatterProCheckoutUrl`, `shouldShowLocalProDiscovery`, `createDarkmatterProControllerState`, and `reconcileDarkmatterProStatus` and wires Settings -> Darkmatter Pro and dismissible local contextual discovery without automatic network calls on open.

## Observer Access Banner and Contextual Unavailable-Action Interfaces (#58, #23)

- `WORKSPACE_SHELL_CONTRACT.optional_adapter_methods` declares `fetchSharedAccessStatus`, `requestContributorAccess`, and `openSeatManagement`, wired in `web/morphogenesis/local_http_adapter.js` (`POST /api/v1/cloud/access-request` bound to `{ repository, requested_role: "contributor" }`).
- `web/morphogenesis/workspace_shell.js` exports `OBSERVER_BANNER_COPY`, `normalizeSharedAccessRole`, `createSharedAccessControllerState`, `reconcileSharedAccessContext`, `evaluateObserverBanner`, `evaluateUnavailableActionGuidance`, and `createSharedAccessCoordinator`, and exposes `getSharedAccessState`, `reconcileSharedAccess`, `openActionGuidance`, `closeActionGuidance`, and `requestContributorAccess` on the mounted workspace API.
- `#observer-access-banner` renders the persistent Observer role banner with `"Request Contributor access"` or `"Review seats"` (for authorized administrators); `#popover-action-guidance` renders a single keyboard- and touch-dismissible explanation popover with Escape focus restoration and zero network or write side effects on open/dismiss; Settings (`#popover-host-menu`) renders `[data-settings-role-section]` showing the verified role and shared request status while suppressing promotional sales pitches for verified Observers.


## Darkmatter Pro Activation Button Transition (#78 Step 1)

`web/darkmatter-ui.test.mjs` accepts both the legacy `Enable Pro in this repo (backend = darkmatter)` and the unified `Enable Darkmatter Pro for this repo` label during the #78 transition window.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- CLI/RPC/protocol surfaces (66): `internal/server/activity_handlers.go`, `internal/server/activity_handlers_test.go`, `internal/server/adapter_evidence_handlers.go`, `internal/server/adapter_evidence_handlers_test.go`, `internal/server/capsules_handler_test.go`, `internal/server/cloud_account_handlers.go`, `internal/server/cloud_account_handlers_test.go`, `internal/server/cloud_connect.go`, `internal/server/cloud_connect_test.go`, `internal/server/cockpit_handlers.go`, `internal/server/cockpit_handlers_test.go`, `internal/server/codebase_handlers.go`, `internal/server/codebase_handlers_test.go`, `internal/server/connectors_delivery_handlers.go`, `internal/server/connectors_delivery_handlers_test.go`, `internal/server/controlplane_handlers.go`, (+50 more)
- Manifest authority path: `.decapod/managed/.manifest.json`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `c3133619469ee40d599e7d7d2a8f43d965e0b4933a297f125a77aa2cc4c70b1f`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (5 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (304 files), `scripts/` (1 files), `tests/` (2 files), `web/` (88 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->

## Voice and account controls

The desktop Settings panel groups local folder and appearance actions, session flight and reading speeds, and a link to the web workspace. Account administration remains subject to the host’s available controls. No purchase starts here. In Amnion, review a dictated draft before Run. Read draft uses current input. Play both uses the question and reply title and summary from one history entry. Stop or Escape interrupts playback before closing the panel.


## Workspace Shell Host Callbacks & Hands-Free Voice DOM Contracts

- **`mountWorkspace` options (`web/morphogenesis/workspace_shell.js`):** Accepts optional `onAddRepositories`, `onReorderRepositories(orderedKeys)`, and `onRemoveRepository(repo)` callbacks alongside `hostMenuActions.onAddRepositories`.
- **DOM contracts:** `[data-workspace-action="add_repositories"]`, `[data-workspace-action="toggle_estate_edit"]`, `[data-access-tier="admin|contributor|observer|free"]`, `#btn-amnion-mic`, and `#amnion-voice-whisper`.
- **Regression tests:** `web/morphogenesis/workspace_webgl_fallback.test.mjs` covers multi-org hover-focus, click-filter & unclick restore, Workspace dropdown Edit/Add/Tier pills, and hands-free spoken Amnion execution with popup closed.

## Amnion Routing, Dispatch, Stashed Tray & Voice Hotkey Contracts (`#62`)

- **Loopback HTTP Endpoints (`internal/amnionbridge`):**
  - `GET /api/amnion/v1/routing?repo=<id>` and `PUT /api/amnion/v1/routing` (`{ repo, harness, model, reset }`).
  - `POST /api/amnion/v1/dispatch` (`{ repo, prompt, source, harness?, model? }`) -> `202 Accepted` `{ status: "ack", intent, envelope }` (`schema_version: "darkmatter.orchestration_envelope.v1"`).
  - `GET /api/amnion/v1/stashed?repo=<optional>` -> `{ items: StashedIntent[] }`.
- **DOM & Keyboard Contracts (`web/morphogenesis/workspace_shell.js`):** `#dm-amnion-route-btn`, `#dm-amnion-route-panel`, `#dm-route-harness-select`, `#dm-route-model-select`, `#dm-route-apply-btn`, `#dm-route-reset-btn`, `#dm-amnion-minimize-btn`, `#dm-stashed-tray`, `#btn-stashed-tray`, `#stashed-tray-count`, `#popover-stashed-tray`, and global `Alt+Space` voice hotkey.
- **Permanent Regression Proof:** `internal/amnionbridge/routing_test.go` and `web/morphogenesis/workspace_webgl_fallback.test.mjs` (23/23 passing, enforcing zero `localStorage` and zero U+2014 em-dashes).

## Top-Right Keybindings Removal & `loadingRepoKey` Contract

- **`WorkspaceStore.getState()`:** Exposes `loadingRepoKey: string | null`.
- **Settings DOM contract:** `[data-settings-action="keybindings"]` opens `#shortcuts-backdrop`; `#btn-shortcuts` is no longer rendered in `pill-top-right`.
- **Regression test:** `web/morphogenesis/workspace_webgl_fallback.test.mjs` asserts `#btn-shortcuts` absence, Settings keybindings launcher, and exact `Loading DecapodLabs/beta…` text while loading a second repo.

## Threaded Agent Streams, Voice/Live Call & Spatial Context Contracts (`#64`)

- **Keyboard & DOM Contracts (`web/morphogenesis/workspace_shell.js`):**
  - `C` -> `#amnion-horizon.is-compact` + `#dm-amnion-expand-btn` (`⤢`); `⌘+C` -> expanded `#amnion-horizon`; `V` -> voice (`#btn-amnion-mic`, `#dm-amnion-inline-mic`); `⌘+V` -> Live Call (`#dm-live-call-pill`); `⌘+1..9` / `⌘+Space` / `⌘+0` -> `#amnion-active-thread-badge` & `#dm-amnion-thread-pill`; `Shift+V` -> View Layers.
- **Adapter Hooks:** `store.adapter.dispatchAmnionIntent({ repo, prompt, source, thread_index, parent_intent_id, spatial_context, active_threads })` and optional `store.adapter.synthesizeSpeechONNX(text)`.
- **Regression Proof:** `web/morphogenesis/workspace_webgl_fallback.test.mjs` (`587/587` tests passing across `web/morphogenesis/*.test.mjs` and `web/*.test.mjs`, enforcing zero `localStorage`, zero hardcoded `/api/...`, and zero U+2014 em-dashes).

## Hover-to-Open & Clear-Filter DOM Contracts

- **`[data-lens-clear-filter="true"]`:** Rendered in `#popover-lens-explorer` header (`Show all`) whenever an organization filter is active in `Organizations` or `Repositories`.
- **Regression proof:** `web/morphogenesis/workspace_webgl_fallback.test.mjs` (`589/589` tests passing) verifies hover-open on `#btn-estate` and `[data-lens-stat="galaxy_orgs"]`, immediate `Selected ✓` + `Show all` on first click, and immediate deselection + repo count restoration on second click.

## Decapod DB Session Persistence & ToS-Compliant Harness Contracts (`#72`)

- **`GET /api/amnion/v1/stashed` & `POST /api/amnion/v1/dispatch`:** Return `persistence_target` (`decapod_db | local_fallback | memory_only`), `decapod_configured`, and `pincher_connected`, alongside per-session `thread_index`, `todo_ids`, `todo_cardinality` (`create_new | attach_existing | fan_out_many`), and `spatial_context`.
- **`HarnessOption`:** Includes `cli_binary`, `installed`, and `tos_compliant: true`, defaulting `models` to `["latest"]`.
- **Regression proof:** `internal/amnionbridge/routing_test.go` (`TestDecapodDBSessionPersistenceAndTodoCorrelation`) and `web/morphogenesis/workspace_webgl_fallback.test.mjs` (`591/591` web tests passing).

## Bundled Runtime Manifest & Freshness Check Contracts (`#77`)

- **`scripts/build-release.sh` defaults:** Emits `darkmatter.bundle.v1` manifest entries with `components.pincher` (`version: "0.4.0"`, `commit: "5849a33acef4c0bf02dc1f10c3292879abc6395e"`, `protocol: "pincher.host.v1"`, `embedded_decapod: "0.185.0"`), `components.amnion` (`version: "0.4.0"`, `commit: "bf675d07d78d34e8ad1c79ef4891d43dd785775d"`), and `components.decapod` (`version: "0.196.1"`, `commit: "dc146e6e68cff77e53594638b972f7365a6f1b33"`).
- **`scripts/check-runtime-freshness.sh` (`darkmatter.runtime_freshness.v1`):** Exposes `--check-freshness` (also callable via `scripts/build-release.sh --check-freshness`) and `--expected-{pincher,amnion,decapod}-version`. Returns JSON `{ schema_version, status: "ok"|"blocked", blocked: bool, components: { pincher, amnion (crate: "amnion-ai", binary: "amnion"), decapod }, blockers: [...] }` with exit code `0` on `ok` and `2` on `blocked`.
- **Bridge health & packaged dispatch contracts:** `GET /api/amnion/v1/status` reports `pincher.healthy: true`, `pincher_protocol: "pincher.host.v1"`, `embedded_decapod_version: "0.185.0"`, and verified `darkmatter.bundle.v1` component digests; `POST /api/amnion/v1/dispatch` returns `202 Accepted` with `darkmatter.orchestration_envelope.v1` and immediate `ack` on valid requests and fails closed (`400 empty_prompt`, `401 unauthorized`, `403 repo_forbidden`) on invalid inputs.
