# Security

## Bounded Process-Tree Isolation, Zero-Leak Teardown & Non-Destructive Resource Reclaim (#124)

- **Dedicated process-group confinement across supervised children (`internal/amnionbridge/bridge.go`, `internal/terminal/session.go`):** Both local PTY shells (`Setsid: true, Setctty: true`) and the shared local Pincher child (`Setpgid: true`) run in isolated POSIX process groups so teardown (`stopChild`, `Session.Terminate`, `Bridge.Close`, `Manager.Close`) deterministically reaps the entire process group (`-pgid`) and leaves zero lingering descendant processes or open sockets.
- **Loopback-authenticated resource telemetry & reclaim (`internal/server/workstation_handlers.go`):** `GET/POST /api/v1/workstation/resources` remains gated behind `enforceLocalAuth(w, r, true)` (loopback origin check + per-process cryptographic `X-Darkmatter-Workstation-Token`, blocked in remote view), exposes only numeric runtime resource counters (zero source code, credentials, transcripts, or repository file paths), and never grants governance authority or weakens Decapod isolation boundaries.
- **Shared-frontend & native browser isolation preserved (`web/morphogenesis/workspace_{substrate,mesh3d,shell}.js`, `desktop/macos/DarkmatterApp.swift`):** Visibility suspension and bounded LRU cache eviction preserve all 17 `SHARED_FRONTEND_ALLOWLIST` fail-closed audit invariants (zero `innerHTML`, zero `localStorage`, zero external URLs, zero `/api/` paths, zero confidential tokens) and suspend native `IsolatedBrowserManager` tabs on `applicationDidHide` without bridging external page content into Darkmatter IPC.

## Dependency Cascade Workflow & Supply-Chain Integrity Boundaries (Phase 2)

- **Zero-trust dispatch verification (`scripts/cascade-upgrade-deps.py`, `.github/workflows/cascade-upgrade.yml`):** Incoming `repository_dispatch` (`upstream-release-published`) `client_payload` values are never trusted to select versions or commits. `scripts/cascade-upgrade-deps.py` independently resolves latest stable non-draft, non-prerelease GitHub Releases for `DecapodLabs/{decapod,pincher,amnion,memoria}`, verifies required release assets, dereferences annotated tag refs to verified 40-character lowercase hex commit SHAs, confirms `crates.io` `max_stable_version` parity, and parses `decapod_kernel` directly from `DecapodLabs/pincher`'s `Cargo.toml` at its latest release tag.
- **Fail-closed diamond invariant & downgrade refusal:** Refuses to mutate `scripts/build-release.sh` whenever `pincher`'s embedded `decapod_kernel != latest_decapod` (`waiting_on_diamond`, exit `2`), whenever upstream releases or crates are incomplete (`waiting_on_upstream`, exit `3`), or whenever any resolved upstream version or explicit `--target-version` would downgrade below current defaults (`downgrade_refused`, exit `4`).
- **Least-privilege tokens, workflow injection defense & public-repo hygiene (`.github/workflows/cascade-upgrade.yml`, `.github/workflows/emit-release-cascade.yml`):** Both workflows guard execution to `github.repository == 'DecapodLabs/darkmatter'`, scope minted GitHub App tokens strictly to `DecapodLabs/darkmatter` (receiver) or `DecapodLabs/homebrew-tap` (emitter, with `contents: read` workflow permission), route all `inputs.*` and `github.event.*` expressions exclusively through `env:` bindings rather than inline shell interpolation, emit repo-relative paths rather than workstation paths, and enforce zero private repository or secret leakage via `scripts/test_cascade_upgrade_deps.py`.

## Unattended Briefing Scope Isolation, Scoped Prerequisite Rejection & Execution Layer Non-Inheritance (#139, #127)

- **Pre-aggregation principal scope & ZeroSecretGate (`internal/scene/briefing.go`, `internal/server/scene_handlers.go`, `internal/server/remote_view.go`, `internal/server/zero_secret_gate.go`):** `BuildReturnToWorkBriefing` evaluates `BriefingActorScope.Allows` on every notification, window state, scene/snapshot source, and resource observation *before* aggregation or counting. Revoked principals fail closed immediately with zero leaked task IDs, titles, counts, repository names, or resource metrics. `GET /api/scene/v1/return-to-work-briefing` enforces `RemoteViewAuthorizer` (401 on revoked/expired tokens, 403 on out-of-scope repos) and `ZeroSecretGate.ServeGated`. Conversation summaries are strictly rejected (`derived_from_conversation_summary: false`), and claimed-only done tasks or stale/unqualified checks can never enter `independently_qualified`.
- **Fail-closed automation proxy & scoped prerequisite guards (`internal/amnionbridge/automation.go`):** All `/api/amnion/v1/automation/*` routes require loopback origin validation + `X-Amnion-Token` and are blocked in remote read-only view. `ValidateAutomationRule` rejects unallowlisted repos, unbounded polling/concurrency/retries, and active rules lacking `explicit_authorization_ref`. `EvaluateScopedPrerequisiteResolution` resolves only the exact `(prerequisite_id, repo_id, task_id, scope, expected_revision_sha)` tuple and rejects wrong IDs, duplicate `reply_id`s, expired prerequisites, scope/revision drift, and any request for blanket execution or verification authority (`grants_execution_authority: false`, `grants_verification_authority: false`, `grants_blanket_authority: false`).
- **Fail-closed isolation admission & zero warm-layer authority inheritance (`internal/workstation/runtime_adapters.go`, `internal/workstation/execution_layers.go`, `internal/server/workstation_handlers.go`):** `EvaluateAdapterAdmission` and `POST /api/v1/workstation/workloads` refuse unavailable stronger isolation profiles (`403 isolation_boundary_denied`, `fallback_occurred: false`) with zero silent downgrade to `host_process`. `ExecutionLayerManager` strips and refuses `.env*`, `*.pem`, `*.key`, SSH keys, `cloud-account.json`, `credentials.json`, `conversations/`, `transcripts/`, `.decapod/{data,workspaces,sessions,governance.json}`, and `*.pid`/`*.sock` from immutable baselines, mints fresh per-attempt `AttemptAuthorityScope` tokens (`inherited_from_layer: false`, `inherited_credentials: false`), blocks concurrent attempts targeting the same non-disposable external effect target (`ErrSharedExternalTargetConflict`), and verifies zero residual worktree/temp paths after cancellation or revocation.

## Workstation Terminal, Isolated Browser, Continuity & Workload Security Boundaries (#116, #120–#127)

- **Authenticated loopback & cross-origin isolation (`internal/server/workstation_handlers.go`, `internal/server/workstation_security_test.go`)**: All workstation mutating endpoints (`/api/v1/terminal/*`, `/api/v1/workstation/*`) require cryptographic session tokens (`X-Darkmatter-Workstation-Token`) issued only after `loopback.RequestRejection` passes, plus single-use 30-second WebSocket tickets (`/api/v1/terminal/sessions/{id}/ws-ticket`). Cross-origin HTTP/WebSocket requests, missing/forged tokens, and `--read-only`/`--fixture`/`--snapshot`/remote-view modes fail closed (`403 Forbidden`).
- **Repository-scoped PTY & escape-sequence mediation (`internal/terminal/session.go`, `internal/terminal/escape_filter.go`, `web/morphogenesis/terminal_surface.js`)**: Terminal sessions execute only inside canonicalized, symlink-resolved registered worktrees with isolated POSIX process groups (`Setsid` PGID) for deterministic orphan reaping. Both server-side `EscapeSanitizer` and client-side `@xterm/xterm` OSC handlers block OSC 52 clipboard exfiltration, unsafe OSC 8 URI schemes (`javascript:`, `file:`, `data:`), and OSC 7/1337 host-integration sequences. Every session explicitly carries `grants_governed_proof: false`; terminal output never confers governance approval or verified completion.
- **Native isolated browser surface (`desktop/macos/DarkmatterApp.swift`, `desktop/macos/test-security.sh`, `web/morphogenesis/browser_surface.js`)**: Isolated browser tabs run in a dedicated non-persistent `WKWebView` data store (`WKWebsiteDataStore.nonPersistent()`) with zero Darkmatter IPC handlers (`userContentController`), rejecting `file://`, `javascript:`, `data:`, `blob:`, `about:`, and Darkmatter loopback origins. Web mode never embeds arbitrary cross-origin `<iframe>` tags.
- **Continuity, bounded cache & runtime adapter fail-closed posture (`internal/workstation/*.go`)**: Continuity journals write atomically (`0600`) with query strings/fragments stripped, zero transcripts/credentials persisted, temporary-view isolation (`#21`), and OS `kern.boottime` reconciliation that never fabricates running state or silently re-executes commands. Runtime adapter admission (`EvaluateAdapterAdmission`) fails closed without silent downgrade, and optional dogfood friction logging (`internal/workstation/friction.go`) requires explicit consent and redacts secrets before persistence.

## Experiential Motion & Machined Copy-Bar Security Boundaries

- **Zero unsafe DOM sinks & StrictCSP compliance (`web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace.css`, `web/darkmatter-ui.css`):** All copy-bar token spans and SVG icons are built solely via `createElement` / `createElementNS` and `textContent` (zero `innerHTML` / `outerHTML` / `eval`), dynamic spring CSS custom properties use `CSSStyleDeclaration.setProperty` rather than inline `style` attributes (`StrictCSP` `style-src 'self'`), and all 17 files in `SHARED_FRONTEND_ALLOWLIST` continue passing `auditSharedFrontendFile` fail-closed with zero external URLs or confidential identifiers.
- **Clipboard fallback hygiene & transient-workspace guard:** `copyTextWithFallback` creates an off-screen read-only `<textarea>` only when `navigator.clipboard.writeText` is unavailable or denied and unconditionally removes it in `finally`. Perspective permalink copy bars re-evaluate `canCopy()` (`canCreatePerspectivePermalink()`) at click time so temporary repository views remain blocked from copying or bookmarking links.

## Cross-Harness Session Inspection Fail-Closed & ZeroSecretGate Boundary (#130)

- **Server-side authorization, opt-in consent, and secret gating (`internal/server/cross_harness_handlers.go`, `internal/server/remote_view.go`, `internal/server/zero_secret_gate.go`):** `GET /api/v1/sessions/cross-harness` is strictly read-only (`POST` returns `405 method_not_allowed`), requires explicit `opt_in=true` before reading external host observations (never running an always-on background collector or implicitly uploading data), enforces live principal/repo/account/revocation boundaries via `RemoteViewAuthorizer` (omitting unbound external sessions and foreign repo/account observations in remote view mode and rejecting wrong accounts or repos with `403` and revoked/expired tokens with `401`), scrubs raw conversations, hidden reasoning, and secret patterns before emission, and executes inside `ZeroSecretGate.ServeGated` (`X-Darkmatter-Secret-Gate: enforced`; fail-closed `500 secret_guard_blocked` on any surviving secret canary, pattern, forbidden JSON field, or secret header).
- **Client XSS, cycle, and authority-confusion boundaries (`web/darkmatter-ui.js`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`):** All cross-harness spans and metadata render exclusively via `textContent` (zero `innerHTML`), cyclic `parent_span_id` chains are broken iteratively in O(N) time without stack overflow, revoked or mismatched account/repo contexts return zeroed redacted payloads with zero leaked IDs or counts, and execution activity spans never grant admission, approval, delegation, or Decapod verification authority.

## Live Grant Enforcement, Spatial Delegation Boundary (#80) & Work Inspection Fail-Closed Posture (#113)

- **Server/kernel grant & restricted-relationship confidentiality (`internal/server/server.go`, `internal/server/remote_view.go`, `internal/server/ownership_delegation_80_test.go`)**: All remote single-repo observation routes—including `/api/manifold/source-revision` and `/api/v1/manifold/source-revision`—execute exclusively against the principal-scoped `activeProvider` and fail closed on unauthorized, expired, or live-revoked tokens/principals. Named task ownership and lease state never confer write, approval, or delegation authority in remote view mode; server-side handlers reject POST delegation/mutation routes regardless of client headers, and restricted cross-repository relationships and foreign-tenant identifiers are omitted across search, graph, export, and history endpoints.
- **Work inspection read-only & zero-leak boundary (`web/darkmatter-ui.js`)**: `projectWorkInspection` drops unauthorized records before aggregation, returns zeroed redacted payloads when access is revoked or denied, refuses to mark stale/partial/publication-pending records as accepted facts, enforces `observation_only_not_delegation`, and renders strictly via `textContent` with zero unsafe DOM sinks.

## Authorized Knowledge (#96), Fleet Activity (#81) & Ask Amnion Shipped Inspection (#97) Zero-Leak & Read-Only Boundary

- **Fail-closed authorization across knowledge, fleet, and shipped projections**: `isKnowledgeRecordAuthorized`, `projectDecisionKnowledgeInspection`, `isFleetRecordAuthorized`, `projectFleetActivityInspection`, and `projectAmnionShippedBriefing` (`web/morphogenesis/workspace_substrate.js`) drop all unauthorized or revoked records before computing counts, denominators, stage totals, harness/session breakdowns, topology edges, drill-downs, or search hints (`buildAuthorizedKnowledgeSearchHints` and `buildAuthorizedShippedSearchHints` return `[]` on revoked access).
- **Historical instructions as data & zero implicit authority**: Signed observations carry `permission_effect: "observation_only_not_permission"`, and `wrapHistoricalInstructionAsData` tags all historical instructions with `data_only: true, executable: false, approval_granted: false, delegation_granted: false, publication_granted: false`. `#96`, `#81`, and `#97` enforce `read_only: true` with zero implicit delegation, approval, publication, surveillance, or unsupported savings claims, and DOM renderers (`renderKnowledgeInspectionSection`, `renderFleetActivityInspectionPanel`, `renderAmnionShippedBriefingPanel`) avoid `innerHTML` completely.

## Local Cloud Account Custody & Bridged Entitlement Fail-Closed Boundaries

- PKCE verifier and state never leave the loopback process; a forwarded authorization code is useless without them, and state is single-use with a 10-minute lifetime, which also prevents login CSRF.
- The hosted session and the GitHub OAuth provider token are stored only in `~/Library/Application Support/Darkmatter/cloud-account.json` (mode 0600, directory 0700, atomic replace) and are never returned by any status route (`GET /api/v1/cloud/status` or `GET /api/v1/cloud/account`). Sign out revokes the remote session best-effort and deletes the file. The provider token is sent only to the first-party sync action over TLS so the service can read GitHub authoritatively; it is never logged.
- Discovery fails closed unless `/functions/v1/decapod-onboarding/config` reports a `project_origin` matching the exact pinned API origin (`https://api.decapodlabs.ai` or its pinned failover `https://goyxpcmxetztjlrrcwew.supabase.co`) and an `sb_publishable_` key. Air-gap (`--air-gap`) and remote-view modes keep all `/api/v1/cloud/*` routes disabled fail-closed with zero external network egress, and `--read-only` rejects `POST /api/v1/cloud/init-backend` with `403 read_only_mode`.
- Bridged `cloudaccount` repository entitlement verification (`Manager.VerifyRepositoryEntitlement`, `CloudConnector.verifyRepositoryEntitlement`) always fails closed (`403 entitlement_unverified`) unless the server authoritatively confirms `backend_authorized: true` for the exact requested `owner/repo` slug matching the local Git remote; revoked, pending, denied, or mismatched verdicts never mutate `.decapod/config.toml`.
- Billing portal and checkout URLs remain strictly sanitized through `sanitizePortalURL` / `isAllowedDarkmatterExternalUrl` (`https://` only, zero credentials in URL, allowlisted `decapodlabs.ai`, `*.decapodlabs.ai`, `billing.stripe.com`, and `checkout.stripe.com` hosts), falling back to `https://decapodlabs.ai/darkmatter/?intent=onboard&purchase_contract=darkmatter_pro&source=desktop` rather than legacy `/signup/` paths.

## Mac updates

Skip update checks for air-gap, remote, custom executable and unknown launch configurations. Require a clean official HTTPS tap on main, a fast forward limited to the formula and README, and an unchanged recipe apart from version and SHA-256. The package manager verifies the download. Check bundle structure, code signature integrity and CLI version before launch. An ad hoc signature does not establish Apple distribution identity. The updater passes no workspace options to Git or Homebrew. The guide renders release text as data. A web message can request native confirmation only for a pending native update.


## Threat Model

Opening an untrusted repository can expose source, paths and private work records. Treat repository text as data. The loopback server checks request origin through `internal/loopback`. Keep local action controls disabled during read-only inspection.

## Native project selection

Only a main-frame message from the exact loopback origin may request the Mac folder picker. The native panel supplies the folder after confirmation. Cancellation leaves the preference unchanged. The launcher keeps the previous value locally when replacing a selection and never returns either path to the web bridge. The preference affects discovery on a later launch without changing the running investigation.

## Authentication

Local viewing requires no service login. A shared locator identifies a view.

## Authorization

Receiving a locator grants no access to files, service data or agent actions. Recheck permissions before resolving an external source.

## Investigation boundaries

Use literal pathspecs for history and follow operations. On return from All Workspaces, re-read repository access and carry view locators only when identity, scope and the observed revision still agree. A prior decision card is never evidence for the new observation.

An inventory with a missing selected tree, an out-of-order path or an invalid cursor cannot extend scope for a source read. Static targets outside the preview must still occur in the eligible committed path set.

## Data Classification

Keep credentials, session files, local databases and private proofs outside Git. In temporary views the role menu, Amnion and programmatic link API must withhold links containing repository identity, revision or focus. Verify this behavior after switching repositories with a menu open.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Security/policy/auth surfaces (16): `internal/delivery/policy.go`, `internal/eval/comprehension_eval.go`, `internal/eval/comprehension_eval_test.go`, `internal/eval/comprehension_test.go`, `internal/eval/human_study_protocol.go`, `internal/eval/human_study_protocol_test.go`, `internal/eval/release_gate.go`, `internal/eval/release_gate_test.go`, `internal/eval/scale_budget.go`, `internal/eval/scale_budget_test.go`, `internal/eval/workstation_baseline.go`, `internal/eval/workstation_baseline_test.go`, `internal/lenses/security.go`, `internal/scene/comprehension_eval_test.go`, `internal/server/security_hardening_test.go`, `internal/server/workstation_security_test.go`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `b5c4737016767afe4a3a06902bd5bb47235f6398cec7b77125aa5c07cf948a42`
- Significant implementation surfaces: `.github/` (3 files), `README.md/` (1 files), `cmd/` (6 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (310 files), `scripts/` (3 files), `tests/` (2 files), `web/` (94 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->

## Speech and account boundaries

The native account action accepts no destination from the page. Offer it only after local health explicitly reports air-gap enforcement off and no remote view. Local browser input never starts browser speech recognition. The main frame at the exact loopback origin may request dictation, subject to a native confirmation and system permissions. Require on-device recognition and stop recording within 45 seconds or when the app resigns active. Browser speech recognition may send audio to a browser service and requires an explicit warning and confirmation. Only local synthesis voices may speak workspace content. Dictation creates editable input and has no submission authority.
