# Intent

## Work Progress, Avoidable Human Intervention Inspection (#113) & Authorized Ownership/Delegation Qualification (#80)

- **Inspect avoidable human intervention and verified progress in the existing Work view (#113):** Authorized engineers inspect directly inside the existing Work view (`web/darkmatter-ui.js`, reusing existing typed repository/task/attempt/evidence projections without introducing a new orchestrator, authority, transcript collector, or parallel status system) whether an agent-run workstream is progressing toward a verified outcome, where attention is genuinely required, and how much measured effort was spent on avoidable operator repair. Darkmatter separates verified completion from activity, claimed-only completion, and pending publication; detects repeated failures without changed inputs; preserves legitimate waiting (authority, CI, review, dependencies); explicitly classifies human interventions into `required_authority`, `required_clarification`, `avoidable_repair`, and `unknown_cause` (with an explicit disclaimer that a low intervention count is not evidence of quality); surfaces measured effort and latency with denominators, scope, and provenance (marking missing metrics `unknown` with zero unsupported spend estimates, token rankings, hidden reasoning, or implied provider performance); makes active repository, task, agent/harness/model, and selected revision legible as observation-only host binding; and never presents stale, partial, or unauthorized records as accepted facts.
- **Qualify authorized ownership context and spatial delegation (#80):** Server/kernel boundaries (`internal/server/server.go`, `internal/server/remote_view.go`) enforce live grant, scope, and revocation checks across differing principals, expired/stale tokens, live token and principal revocation, and unauthorized spatial delegation/mutation requests (no UI-only enforcement), keeping named ownership and lease responsibility strictly separate from permitted actions and preventing leakage of restricted repositories or restricted cross-repository relationships across search, graph, export, and history surfaces while preserving local-free observation.

## Fleet Activity, Coordination Overhead, Knowledge Inspection & Ask Amnion What Shipped (#81, #96, #97)

Darkmatter exposes authorized read-only decision knowledge inspection (`#96`), qualifies fleet activity and coordination overhead (`#81`), and answers "What did we ship yesterday, what remains unverified, and where do you need me?" (`#97`) directly from existing authorized projections in Mesh and text—reusing `#45–#48`, `#51`, `#81`, and `#96`:
- **Authorized read-only knowledge inspection (#96):** From any authorized decision, engineers inspect exact source revisions, dependencies, considered alternatives, conflicts, subsequent corrections, and affected downstream work. Recorded use stays strictly separate from inferred links, observations (including signed observations) never grant permissions, partial coverage/stale caches stay separate from observed absence, higher-order patterns emit only where authorized data meets explicit support thresholds with denominators/missing data/uncertainty behind progressive disclosure, and revoked/unauthorized scopes leak zero IDs, counts, labels, topology edges, search hints, or payloads.
- **Attributable activity & high-volume deduplication (#81):** Separates productive execution, coordination, passive events, retries, verification, and unresolved states while keeping observed, estimated, missing, and cached telemetry distinct (never blending estimated durations into observed totals). Across multiple harnesses, sessions, clones/worktrees, historical revisions, and a synthetic 4,000-commit day (including retries, reverts, merge commits, and multiple commits per outcome), Darkmatter surfaces deduplicated verified outcomes and unresolved/reverted/unknown work alongside raw commit volume with drill-down and unknown-coverage disclosure. Commit volume never implies productivity, and surveillance or unsupported savings claims are prohibited.
- **Evidence-backed shipped briefings & estate focus-return (#97):** Groups changes by intended outcome and exact revision, distinguishes `proposed`, `pushed`, `verified`, `merged`, `deployed` (strictly requiring matching deployment evidence), `reverted`, and `unknown`, links authorized proofs and controlling decisions, and discloses timezone, scope, and freshness. Genuine human decisions are strictly separated from agent-recoverable failures. Users can focus any authorized result in the estate and return without losing context using keyboard or text alone (no voice required). Inspection stays read-only, historical instructions are treated strictly as data, zero implicit delegation/approval/publication occurs, and revoked or unauthorized access leaks zero totals, hints, or private identifiers.

## Decision-by-Decision Trajectory Replay and Evidence-Change Review (#47)

Engineers can step through a recorded investigation trajectory one decision at a time, highlight the modules affected at each step, scrub back to the start, and distinguish recorded observations from inferred links without ever executing a recorded action. Using a self-contained, zero-network synthetic investigation fixture with an original assumption, two citing decisions (one explicit dependency and one informational citation), and a later correction, reviewers can move between the original revision and the current revision, inspect the recorded reason behind explicit selection, and return to the exact prior selection (step, decision, module, revision, and focus). Darkmatter displays `"review suggested"` strictly for explicit dependencies affected by a correction on the active revision lineage (never for informational citations, unrelated citations, or divergent forks), preserves explicit uncertainty for missing, disputed, or partial evidence, emits zero hidden identifiers or counts for restricted records, and never displays a signed observation as authorization.

## Stabilization of Local Discovery, Lifecycle, Adapter Transport, Refresh Validation, Amnion Diagnostics, and Investigation Concurrency (#102-#107)

- **Truthful local project discovery (#102):** Startup CLI logging (`cmd/darkmatter/main.go`), HTTP discovery responses (`internal/sqliteadapter/scanner.go`, `internal/server/server.go`), classic UI (`web/darkmatter-ui.js`), and the morphogenesis shell (`web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`) distinguish `missing_root`, `unreadable_root`, `empty`, and `partial_error` scans instead of collapsing all failures into a zero-repository first launch. Readable sibling projects stay accessible alongside broken entries, scanned paths and structured issues are disclosed without initializing or uploading anything, and users receive read-only `Choose folder` and `darkmatter --repo` recovery. Remote views continue redacting host filesystem paths.
- **Browser back/forward cache restoration (#103):** `web/morphogenesis/renderer.js` preserves a restorable lifecycle across `pagehide`/`pageshow` (`persisted: true`) cycles, guaranteeing one active renderer, one shortcut registration, zero duplicate listeners, and session/repository revalidation before restoring private views while permanently tearing down on ordinary unload.
- **Single injectable transport and strict refresh validation (#104, #105):** `web/morphogenesis/local_http_adapter.js` routes every HTTP call (reasoning, programs, investigations, and Amnion via `web/amnion-ui.js`) through the injected `fetchImpl` transport while preserving session headers, `?repo=` scoping, and `AbortSignal` cancellation. Observation refresh (`/api/sdlc/v1/refresh`) rejects non-JSON, empty, 204/205, or schema-incomplete success payloads, retains the last valid observation marked stale without advancing freshness, and offers explicit retry in the Extensions drawer.
- **Actionable redacted Amnion failure recovery (#106):** Amnion routing, provider key setup, and dispatch paths surface structured errors (`session_expired`, `provider_rejected`, `service_unavailable`, `unknown_dispatch_outcome`) instead of `null`, never auto-repeat possibly accepted dispatches, and redact submitted API keys, auth headers, and raw prompt text from diagnostics.
- **Race-safe investigation reopening (#107):** `web/morphogenesis/superstructure_controller.js` guards investigation reopen and repository switch awaits (and error paths) with monotonic generation tokens, abort controllers, navigation invalidation, and repository-access checks so late responses or errors from an earlier reopen never overwrite the active investigation.

## Local GitHub Sign-In Creates a Decapod Cloud Account

A local Darkmatter user (Homebrew or desktop app) can click **Sign in with GitHub** and become a Decapod Cloud user without leaving the local workflow. Signing in creates or reuses the same Supabase Auth account that hosted Darkmatter uses, so one GitHub identity works in both and the user can switch between local and cloud Darkmatter freely. After sign-in Darkmatter synchronizes the GitHub username and profile metadata, the repositories of the GitHub account, and the repositories imported into the local estate. Local use without an account keeps working and stays offline; no network calls are made until the user signs in.

Root cause of the previously dead button: a global rename turned `syncAccountSurfaces()` into a self-call, so every account action threw a stack overflow before reaching the network. A second blocker was that embedded web views refuse script-opened windows after asynchronous work, so the loopback server now opens the authorization URL it generated itself.

## Precision UX Craft, Semantic Control States & Visual Regression Qualification (#88-#93)

Refine Darkmatter's spatial observatory interface at its architectural root (`web/morphogenesis/workspace.css`, `web/darkmatter-ui.test.mjs`, `scripts/ux-craft-qualify.mjs`) without redesigning the product or altering authorization, evidence, or navigation semantics:
- **Semantic colors & WCAG AA contrast (#89):** Define shared `--on-accent`, `--accent-text`, `--focus-ring`, `--focus-ring-soft`, `--control-bg`, and `--control-bg-hover` tokens across dark and light themes; unify `.amnion-mic-trigger` (`Speak V`) into `web/morphogenesis/workspace.css`; close the unmatched popover brace that previously swallowed 420 lines of Account, Appearance (`Light`/`Dark`/`System`), and Settings modal CSS; and fix low-contrast active fallback (`1.85:1 -> 10.13:1`) and light-mode guide beacon (`3.52:1 -> 5.24:1`) buttons.
- **Optical typography, spacing & control geometry (#90):** Enable `font-variant-numeric: tabular-nums`, normalize dock and topbar heights (`--control-h-sm: 28px`, `--control-h-md: 32px`, `.brand-mark` `min-height: 28px`), prevent `.item-top` truncation, and offset `.dm-render-fallback` (`padding-top: 64px`) cleanly below floating chrome.
- **Popup, dialog & narrow-viewport craft (#91, #92):** Restore the centered two-column `.dm-settings-modal` (`min(700px, calc(100dvh - 48px))`) and horizontal `.dm-account-pop-header`, enforce universal `:focus-visible` keyboard outlines, remove the orphaned trailing topbar divider on narrow viewports, hide competing secondary pills below `520px`, and add a clean right-edge scroll fade mask on the narrow mobile dock.
- **Permanent visual & behavioral regression qualification (#93):** Enforce CSS brace balance, zero `U+2014` em-dashes, semantic tokens, AA contrast invariants, and narrow-viewport rules inside `web/darkmatter-ui.test.mjs` alongside the reproducible headless-Chrome audit harness `scripts/ux-craft-qualify.mjs`.

## Packaged Runtime Dependency Qualification (#77)

Darkmatter release packaging pins and consumes exact, independently verified upstream releases—**Pincher `v0.5.0`** (`f3ca0e3479a1492189364f5e26f2d8d30a8e23b0`), **Amnion `v0.4.1`** (`31fe12adf4152125f826808122aa54b341bc3aa4`), and **Decapod `v0.196.1`** (`dc146e6e68cff77e53594638b972f7365a6f1b33`)—checked fail-closed by `scripts/check-runtime-freshness.sh` and verified end-to-end in the exact packaged runtime at All Workspaces with zero loaded repository.

## Estate-Level Spatially Contextual Voice & Chat (#76)

Darkmatter provides one persistent, spatially contextual voice and chat interface across the entire software estate—from All Workspaces down through organization, repository, component, and source line—without requiring a loaded repository, selected workspace, or active agent session to express intent. Spatial focus dynamically enriches the live prompt buffer, explicitly pinned context persists across navigation, and submitted context is snapshotted immutably so navigation never retargets, interrupts, or duplicates work. Empty inventory, disconnected bridge, ambiguous targets, and denied authorization are surfaced explicitly with zero fabricated acknowledgments and zero arbitrary default repositories.

## Mac updates

On supported Mac installations, let an engineer notice and fetch an update without leaving the workspace. Installation and restart require a deliberate action. Preserve the previous session until the new window reports a matching server.


## Product Outcome
Darkmatter gives engineers a way to inspect local files, changes, dependencies and evidence in the context of one selected revision. A solo developer can use it without signing in. A demo must make its synthetic origin clear.

## Scope
The Go client serves an embedded browser workspace. It can inspect an existing directory or read a snapshot. Local viewing does not enroll the checkout or share its database.

## Constraints
Keep credentials, private notebooks, task histories and machine data outside the client distribution. License the client under MIT and retain third-party notices. Never interpret a missing result as successful verification.

## Acceptance Criteria
The fixture labels synthetic evidence. A read-only view cannot trigger local action execution. Navigation preserves revision context. A fresh checkout has no credentials or inherited workspace state. Rebuilding the initial tree must not require historical source refs.

## First exploration
The README uses a synthetic architecture and a fixture-based command to teach the difference between local evidence and example data. A new user can inspect a checkout or a saved snapshot without uploading data. When a repository exceeds the relationship extraction budget, the overview must disclose missing coverage even if zero dependency edges remain.

## Historical investigation

An engineer comparing historical changes can distinguish a measured zero from missing line statistics. A partial list of paths must remain useful even when the provider cannot establish the total.

The engineer needs to identify a historical observation even when several revisions share a date. Spacetime names the selected commit and keeps an incomplete dependency inventory distinct from an observation of no edges.

The historical investigation reader lets an engineer test whether the selected change has supporting proof. A later receipt cannot qualify an earlier revision. A displayed instruction requires an observed scope and a matching execution. Git contributions are discovery hints and cannot establish authorization. Unsupported historical reads leave the source visible with an explicit limit.

## Header revision navigation and tracked historical context (#17, #18)

Reviewers move directly from the workspace header revision pill (`#estate-rev`) into Source without losing their active investigation. Full SHA, branch, and provenance remain inspectable for both keyboard and pointer users, while denied reads or ambiguous abbreviations fail explicitly rather than displaying another revision. Branch/tag selection, full SHA lookup, paged history, arbitrary `.decapod/*` tree browsing, multi-parent merge comparisons, non-destructive head refresh, and access recovery live together in Source.

When inspecting any selected Git revision in Spacetime or Custody, Darkmatter compares tracked `.decapod/` governance and specification files against the selected parent using tracked Git blobs only. Untracked local databases are excluded from historical proof, tracked statements never grant authorization, malformed files and partial/root histories emit explicit diagnostics, and resolved paths follow into Source and Custody at that exact revision.

## Evidence Order-Independence, Rule Reassessment, and Custody Hunk Return (#14, #15, #16)

Duplicate evidence records for the same reference must yield the same status and proof credit regardless of input order (#15). Without an explicit authorized version order, unresolved disagreement never grants current proof, access restrictions stay protected without leaking hidden details, equal references in other repositories, revisions, or attempts cannot supply proof, and lesson relevance remains separate from support state.

When an adopted rule changes at an unchanged commit or export, Darkmatter identifies which checks need repeating beside the original decision, evidence, and revision (#16). Proposals alone leave active decisions unchanged, only obligations depending on changed rules require recheck, fresh checks preserve the original historical result, incomplete relationships remain unknown, and inaccessible details stay protected.

Following a selected diff hunk into Custody requires resolving repository, full commit, parent, path, and hunk before switching views (#14). Authorized `action_witness` records remain distinct from `request_dedupe` acknowledgements, task revision, original intent, and execution appear separately, and returning from Custody restores the exact file, hunk, pane, selection, viewport, and focus while cancelling any delayed reply from the prior visit.

## Darkmatter Pro Enrollment, Unified Naming, and Repository Backend Activation (#52, #29, #78)

Personal local repositories remain free with no repository count limit, and opening Settings or contextual workspace discovery surfaces must never sign in, start checkout, or transmit repository or account identifiers without an explicit user click (#52). Across both `web/morphogenesis/workspace_shell.js` and `web/darkmatter-ui.js`, every visible upsell surface uses the unified **Darkmatter Pro** name, removes raw `[repo].backend = "darkmatter"` configuration syntax from buyer-facing copy, explains Pro as shared governed repository knowledge and authorized organizational visibility (not a separate fleet product), uses purchase-oriented CTAs (`See Darkmatter Pro pricing`), and displays authoritative catalog per-seat pricing (Contributor `$50/mo` / `$552/yr`, Observer / Operator `$20/mo` / `$220.80/yr`, per person per repository, with at least one Contributor seat required on the first shared repository) (#78). Engineers on a local repository can explicitly sign in with GitHub, plan per-repository Contributor (`>= 1`) and Observer / Operator (`>= 0`) seats and billing cadence (`month` / `year`), review final confirmed price, tax, and renewal terms on the official Stripe-backed checkout at `decapodlabs.ai`, and enable shared Darkmatter Pro state only after server-verified entitlement confirms the exact repository (#29). Darkmatter Pro covers shared repository seats only, stays strictly separate from model/provider spend, respects account-wide paid-user promotional suppression and Observer role guidance, and remains disabled fail-closed in Sovereign Air-Gap mode.

## Observer Read-Only Workspace Access and Contextual Unavailable-Action Guidance (#58, #23)

When a user holds a verified Observer role on a shared repository (including organization-funded Observers and prior purchasers regardless of promotional suppression), Darkmatter shows a compact, persistent, keyboard- and touch-accessible role banner naming the selected repository and explaining that shared work is reviewable while agent writes require Contributor access (#58). The banner offers "Request Contributor access" for Observers or "Review seats" for authorized administrators, mirrors the verified role in Settings (#52), never implies the Observer role restricts local checkouts or GitHub permissions, never shows promotional sales pitches to Observers on shared workspaces, and never interrupts launch, hover, or navigation with a modal.

When an Observer or a user lacking a required capability activates a restricted action (such as claiming a shared task, recording a shared decision, publishing shared proof, or continuing another agent's work), Darkmatter opens a single short, dismissible contextual popover at the trigger that explains the exact missing capability while preserving selection, file, revision, viewport, and Escape focus return (#23). Outages, offline state, missing evidence, loading, stale status, and policy or GitHub authorization denials remain distinct from role restrictions and never recommend a seat. Opening or dismissing an explanation triggers no protected data fetch, code upload, shared write, or purchase. Contributor access requests require an explicit human click, deduplicate concurrent clicks, distinguish request (`pending`), approval (`provisioning`), and effective verified access (`active`), never fabricate confirmations on error, discard stale replies on repository/account/role/source/organization switch, and never automatically replay a blocked write after approval.


## Darkmatter Pro UI Specification Transition (#78 Step 1)

Transitions `web/darkmatter-ui.test.mjs` to admit the unified `Enable Darkmatter Pro for this repo` activation button label alongside the legacy label prior to landing the #78 UI copy unification.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Tracked significant codebase files: 360 across `.github/` (1), `README.md/` (1), `cmd/` (3), `desktop/` (1), `go.mod/` (1), `go.sum/` (1), `internal/` (276), `tests/` (2), `web/` (74)
- Core modules: 0 | Workflows: 1 | Integration targets: 0
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `1ce05e55ed787e08e72a61fc82bc30d8e2b2fc2f969d4497a5fcd9dbac9a83a5`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (3 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (276 files), `tests/` (2 files), `web/` (74 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->


## Constellation Orgs Hover-Focus, Toggleable Filter, Workspace Dropdown Edit/Tier Pills, and Hands-Free Amnion Voice

- **Bottom Organizations & Repositories navigation:** In `All Workspaces` constellation mode (`web/morphogenesis/workspace_shell.js`), hovering an organization in the `Organizations` explorer smoothly focuses the camera on that organization's cluster (`controller.focusGalaxyOrg`), clicking an organization toggles an active org filter that narrows the bottom `REPOS` count and `Repositories` explorer list to that organization, and clicking the selected organization again unclicks it back to All Organizations.
- **Workspace dropdown consolidation & Access Tier visibility:** The `All Workspaces` dropdown (`popoverEstate`) houses `+ Add repo` (when wired by the host via `onAddRepositories`), an `Edit` mode for reordering (`↑`/`↓`) and removing (`×`) repositories, and explicit per-repository access tier pills (`Admin`, `Contributor`, `Observer`, `Free`).
- **Hands-free Amnion voice:** A compact `#btn-amnion-mic` (`Speak`) trigger beside `Ask Amnion` runs `SpeechRecognition` / native macOS dictation directly into `executeAmnionDirective` and speaks the concise answer back via `speechSynthesis` with an inline whisper status pill — without opening the Amnion popup.

## Universal SDLC Operating Layer: Streamlined Amnion Prompt, Voice Hotkey, Primary-Orchestrator Routing & Stashed Activity Tray (`#62`)

- **Intelligence-first primary routing (zero keyword heuristics):** Every spoken or typed prompt is dispatched straight to the repository's primary orchestrator inside a structured `darkmatter.orchestration_envelope.v1` containing raw `user_prompt`, `fallback_chain` (`primary -> secondary -> tertiary` from `.decapod/config.toml` `[agent.routing]`), `available_harnesses` (`antigravity`, `claude`, `codex`, `pincher` for NVIDIA NIM & OSS), and ordered `recent_intents` so inference itself handles inline harness requests (`"with antigravity"`) and natural follow-ups (`"following up on 3 prompts ago"`).
- **Streamlined Amnion prompt + `Alt+Space` global voice hotkey:** Replaces crowded chat-log clutter with a focused prompt launcher, inline active route pill with local per-repo override (persisted loopback-only, zero `localStorage`), and `Alt+Space` hands-free voice dispatch without opening the popup.
- **macOS-dock-style Stashed Activity Tray (`#dm-stashed-tray`):** Surfaces concise `prompt -> ack -> (question) -> result` cards with one-click `Status`, `Wrap up / Hand off`, and safe inline auth / API-key recovery prompts when a provider returns `401`/`403`.

## Top-Right Bar Simplification & Accurate Project Loading Label

- **Drop standalone `?` from top-right bar:** Removes `#btn-shortcuts` from the top-right utility bar in `web/morphogenesis/workspace_shell.js` and exposes `Keybindings & Shortcuts (?)` inside Settings (`popoverHostMenu`) while preserving the `?` keyboard shortcut.
- **Accurate `"Loading <project>…"` veil label:** `WorkspaceStore` (`web/morphogenesis/workspace_substrate.js`) tracks `loadingRepoKey` when `loadRepo(key)` begins, and `workspace_shell.js` resolves the target repository display name from `meta.repoKey || snap.loadingRepoKey` across both `store.getConstellationRepos()` and `store.estate` so zooming into and clicking a project always displays the exact clicked project name instead of the previously active repository.

## Top-Right Bar UX & Overhauled Settings Workspace

- **Clean top-right bar (`.pill-top-right`):** Removes the standalone gear/cog icon and the standalone moon/sun theme toggle (`#btn-theme`) from `.pill-top-right` while keeping the `T` keyboard shortcut active and synced. Moves the View Guide info button (`#btn-view-guide`) out of the bottom-right corner into `.pill-top-right` immediately to the left of the rightmost circular user avatar button (`#btn-host-menu`), with `#popover-view-guide` anchored cleanly below the top-right bar.
- **User & Settings popup (`#popover-host-menu`):** Clicking the user avatar opens a compact account popup displaying identity (GitHub handle or local user + access tier pill), a `Light` / `Dark` / `System` appearance segmented control backed by a live `prefers-color-scheme` listener, a one-click `Settings` action, `Keyboard shortcuts`, and `Sign out` when signed in. Hosts can optionally set `openSettingsOnAvatarClick: true` to jump straight to Settings on avatar click.
- **Structured 4-section Settings workspace (`#settings-backdrop` / `#settings-modal`):** Organizes Settings into `Account & Profile`, `Appearance & Theme`, `Workspace & Controls` (project folder, navigation/Amnion voice speeds, extensions, keyboard shortcuts reference), and `Darkmatter Pro & Billing` (per-repository enrollment, Contributor/Observer seat selection, explicit separation from model/provider spend, billing portal, and verified Observer role status / Contributor access requests) with Escape focus restoration and zero unsolicited billing or cloud network calls on open.

## Threaded Agent Streams, Thread 0, `C`/`V`/`⌘C`/`⌘V` Live Call & Spatial Prompt Parameters (`#64`)

- **Simplest human-to-AI interface:** `C` opens Amnion in minified compact mode (with `⤢` expand) targeting **Thread 0** by default; `⌘+C` (outside text inputs when nothing is selected) opens the full expanded Amnion chat interface; `V` triggers voice (configurable Hold push-to-talk or Tap latch in Settings, plus clickable `V` inside Amnion); `⌘+V` toggles **Live Call** mode (continuous voice turn-taking with local ONNX neural TTS adapter hook `synthesizeSpeechONNX` and browser speech fallback).
- **Threaded Agent Streams (`#1..#9`) & Thread 0:** `⌘+1..9` targets a specific buffered agent stream directly (lighting up `#N · <thread title>` beside the mic pill without disturbing the 3D canvas), `⌘+Space` cycles linearly through streams (`#1 -> #2 -> ... -> Thread 0`), and `⌘+0` returns to **Thread 0**, the master orchestrator stream that carries visibility into all active threaded agent streams.
- **Spatial selection as prompt parameters:** Zooming into and selecting an org, repository, or component/module automatically attaches structured `spatial_context` (`org`, `repo`, `component`) to every dispatched prompt so users never need to repeat the repository name.
- **Audio reliability & bottom popover polish:** Fixes browser `SpeechRecognition` (`rec.lang`, `interimResults = true`, Safari `onend` interim transcript dispatch, actionable `onerror` messages) and clamps bottom popovers (`workspace.css`) cleanly within the viewport.

## Hover-to-Open Popovers & Live Select/Deselect Org Filter

- **Universal hover-to-open popovers:** Hovering any bottom lens-bar chip (`Orgs`, `Repos`, and view telemetry chips) or top/dock popover button (`All Workspaces`, `View Guide`, `View Layers`, `Camera Presets`, `Stashed Activity Tray`, and `User Avatar` menu) opens its popover smoothly with a 240ms hover-bridge so moving into the popover keeps it open, while clicking pins/toggles it.
- **Intuitive select & deselect in `Organizations`:** Fixes stale closure state in `buildOrgsSpec()` so clicking an org immediately highlights `Selected ✓`, narrows `Repos`, and surfaces a one-click `Show all` reset button in both `Organizations` and `Repositories` headers; clicking the selected org again immediately deselects it and restores all repositories.

## Latest ToS-Compliant Models, Durable Decapod DB Voice/Chat Persistence & Honest Connection Posture (`#72`)

- **Latest models within Terms of Service:** Replaces stale hardcoded 2025 model lists (`o3`, old snapshots) with harness-managed `latest` defaults across all canonical harnesses (`antigravity`, `claude`, `codex`, `pincher`) and dynamic PATH detection (`agy`, `claude`, `codex`, `pincher`) reporting `installed` and `tos_compliant: true`.
- **Durable Decapod DB session persistence & `0|1|N` todo correlation:** Persists every Amnion voice & chat session (**Threaded Agent Streams `#1..#9`** + **Thread 0**) into the target repository's `.decapod/data/decapod.db` (`amnion_sessions` table, falling back to `~/.config/darkmatter/sessions.db` only when Decapod is not yet configured), recording `thread_index`, `parent_intent_id`, `todo_ids`, `todo_cardinality` (`create_new | attach_existing | fan_out_many`), and `spatial_context`, and hydrating sessions across restarts.
- **Honest connection posture (zero fake Acks):** Reports `offline` / `Inspection only · Connect local Darkmatter + Pincher for live agent execution` whenever no live Pincher/bridge is connected instead of pretending an agent ran.

## Bundled Runtime Release Pins & Fail-Closed Freshness Gate (`#77`)

- **Pinned qualified release coordinates for all bundled runtimes:** Darkmatter release packaging (`scripts/build-release.sh`) pins `DecapodLabs/pincher` `v0.4.0` (`5849a33acef4c0bf02dc1f10c3292879abc6395e`, protocol `pincher.host.v1`, embedded Decapod kernel `0.185.0`), `DecapodLabs/amnion` `v0.4.0` (crate `amnion-ai`, binary `amnion`, `bf675d07d78d34e8ad1c79ef4891d43dd785775d`), and `DecapodLabs/decapod` `v0.196.1` (`dc146e6e68cff77e53594638b972f7365a6f1b33`) so packaged releases carry verifiable, exact-commit component provenance rather than `"unknown"` or unverified branch tips.
- **Fail-closed dependency freshness gate:** `scripts/check-runtime-freshness.sh` (and `scripts/build-release.sh --check-freshness`) rejects any missing, stale, or mismatched semver pin or non-40-char commit SHA with an explicit `blocked` JSON report and non-zero exit status (`2`).
- **Packaged end-to-end verification:** Packaged releases are verified in an isolated cache directory against the exact published upstream binaries, proving fresh extraction, SHA-256 integrity, live Pincher health (`pincher.host.v1`, embedded Decapod `0.185.0`), `202 Accepted` Amnion orchestration dispatch, and fail-closed rejection on invalid payloads.
