# Operations

## Whole-Workstation Performance Profiling, Opt-In Diagnostics & Capacity Envelope Operations (#118)

- **Local opt-in latency & resource export:** Start Darkmatter with `--perf-opt-in` (or `DARKMATTER_PERF_OPT_IN=1`, or toggle at runtime via authenticated `POST /api/v1/workstation/performance` with `{"enabled":true}`), then download a privacy-safe local snapshot via `GET /api/v1/workstation/performance?export=1` (strictly local, zero telemetry upload, zero background collector). Invoking `POST /api/v1/workstation/resources` flushes derived caches including the bounded `MultiSQLiteProvider` quick-summary cache (`repo_summary_entries_freed`) and parsed Pincher read cache without terminating live user PTYs.
- **Repeatable capacity envelope & regression gate execution:** Run `GOMAXPROCS=2 node tests/engineering/performance-budget-qualify.mjs --write-artifacts` to build the standalone `CGO_ENABLED=0` binary and execute real Headless Chrome CDP + staged `1`/`10`/`550`/`4,000`-repo + `25k`-event + concurrent `creack/pty` + stalled SQLite source + `#130` 25k disabled-vs-enabled measurements, recording host load averages and honest `MISSED_BUDGET` / `UNVERIFIED_GUI_ONLY` items in `docs/qualification/performance-budget-118.{md,json}`. Keep `GOMAXPROCS=2` when running concurrent builds or validations on shared developer hosts.

## Workspace Continuity Checkpoints, Interruption Recovery & Explicit Reset (#120)

- **Atomic local-only checkpoints & schema recovery (`internal/workstation/journal.go`):** Local native workspace checkpoints reside strictly outside Git/Decapod/Memoria directories (`<os.UserConfigDir()>/darkmatter/workstation-journal/<sha256-key>.json`, mode `0600`) written atomically (`temp -> fsync -> rename + dirsync`) with SHA-256 integrity digests (`darkmatter.workspace_journal.v2`). Truncated `.journal-*.tmp` crash debris never corrupts the last good checkpoint; tampered checksums (`checksum_mismatch_recovered_clean`), truncated JSON (`corrupted_recovered_clean`), and unknown future schemas (`schema_unsupported_reset`) recover cleanly with explicit diagnostics and zero panics, while legacy `darkmatter.workspace_journal.v1` checkpoints migrate cleanly on load.
- **Post-interruption reconciliation & explicit reset (`internal/server/workstation_handlers.go`):** After app relaunch, UI detach, sleep/wake clock jumps, WebSocket disconnects, or OS reboots, call `GET /api/v1/workstation/journal` or `POST /api/v1/workstation/journal/reconcile` to reconcile terminals, governed workloads, and browser tabs truthfully against `DetectOSBootID`, live `terminal.Manager`, `WorkloadReconciler`, `#125` `osProcessInspector`, and `#121` `EvaluateExternalURL` without ever fabricating `"running"` or implicitly re-executing commands. Operators reset persisted workstation state via `POST /api/v1/workstation/journal/reset` (or `DELETE /api/v1/workstation/journal`), leaving `.git`, `.decapod`, and `.decapod/memoria` untouched.

## Automated Release Cuts, Scheduled Cascade Healing & Release-Only Validation

- **Automated release lifecycle (`.github/workflows/release.yml`, `release-please-config.json`, `.release-please-manifest.json`):** Every merged `feat:`, `fix:` (including `fix(deps):` cascade upgrades), `perf:`, or breaking change on `main` runs `googleapis/release-please-action@v4` to maintain a single `chore(main): release X.Y.Z` PR updating `CHANGELOG.md`, `.release-please-manifest.json`, and `VERSION="${DARKMATTER_VERSION:-X.Y.Z}" # x-release-please-version` in `scripts/build-release.sh`. Merging the release PR creates a draft GitHub Release `vX.Y.Z`, builds and smoke-verifies the `darwin/arm64` tarball (`darkmatter_<ver>_darwin_arm64.tar.gz`), `SHA256SUMS`, and `release-manifest.json` on `macos-15` using exclusively the runtime pins in `scripts/build-release.sh` with SHA-256 verification of upstream `pincher`, `amnion`, and `decapod` downloads, uploads to `DecapodLabs/darkmatter` (`--clobber`), mirrors to `DecapodLabs/darkmatter-releases` when `DARKMATTER_RELEASES_TOKEN` or a scoped App token is configured (emitting a clear `skipped_unconfigured` notice otherwise without affecting the public release), and finally publishes the draft (`--draft=false`) so `.github/workflows/emit-release-cascade.yml` notifies `DecapodLabs/homebrew-tap` only once verified assets are live. Manual recovery builds can also be invoked via `workflow_dispatch` (`version` input) or `refs/tags/v*` tag pushes.
- **Scheduled cascade reconciliation (`.github/workflows/cascade-upgrade.yml`):** Runs automatically every 2 hours (`cron: '31 */2 * * *'`) in addition to `repository_dispatch` (`upstream-release-published`) and `workflow_dispatch`, ensuring Darkmatter self-heals missed upstream dispatches while preserving the fail-closed Pincher/Decapod diamond invariant (`exit 2` -> `waiting_on_diamond`).
- **Verified release-only PR validation (`.github/workflows/decapod-validate.yml`):** Automatically classifies genuine `release-please--` / `release-plz-` / `release`-labeled PRs from the immutable `CHANGE_BASE..CHANGE_HEAD` git diff while always preserving exact `CHANGE_EVENT: ${{ github.event_name }}` (never spoofing `push` on `pull_request`). For verified `release_only == 'true'` PRs, skips `decapod validate --refresh-specs` and spec-drift checks and runs `Verify release-only PR governance isolation` to confirm `.decapod/` and agent entrypoints (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `CODEX.md`) are untouched vs `CHANGE_BASE`, log changed files, and execute `python3 -m unittest discover -s scripts -p 'test_*.py' -v`, while all non-release PRs and `push` events to `main` execute full `decapod validate --refresh-specs`. `.decapod/config.toml` binds `.github/workflows/release.yml`, `cascade-upgrade.yml`, and `emit-release-cascade.yml` as reviewed `ci_only = true` sources alongside `.github/workflows/decapod-validate.yml`.

## Bounded In-Process Cache, Ephemeral Event Operations & Optional Valkey Deferral (#126)

- **Zero external cache daemon in default local operation:** Darkmatter operates without bundling, auto-starting, or requiring Valkey/Redis (`DISQUALIFIED_FOR_DEFAULT_LOCAL_INSTALL`). In-process `BoundedCache`, `EphemeralEventBus`, `sceneObservationCache`, and `govTrajectoryObservationCache` handle transient hot reads and event wakeups while SQLite, Decapod, and Memoria remain sole authoritative stores.
- **Inspecting, reclaiming & recovering transient caches:** Operators inspect live entry/byte footprints, TTL expirations, corruption counts, bypasses, subscriber counts, retention evictions, and non-authority flags via `GET /api/v1/workstation/resources` and flush all derived RAM caches plus retained transient event hints without terminating running user PTYs via `POST /api/v1/workstation/resources`. Cache outage, flush, corruption, or process restart transparently falls back to cold authoritative SQLite recomputation (`~10 ms` p95 on synthetic baseline) and explicit SSE `cursor_reset` (`resync_required: true`) / `EventsSince` resync signals.
- **Re-evaluating optional local Valkey:** Re-run `GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/workstation -run TestCacheAndEventQualificationSuite126` and inspect `docs/qualification/cache-and-events-126.{md,json}`. Optional local Valkey may only be revisited if empirical multi-process measurements cross all declared thresholds (`>= 4` concurrent independent Darkmatter processes sharing an estate, sustained cold recompute p95 `> 100 ms`, disk projection hit ratio `< 0.75`, and proven cross-process fan-out bottleneck), strictly behind opt-in private `0600` authenticated Unix-socket IPC with zero default TCP listener.

## Local Workload Lifecycle & Cross-Restart Orphan Reconciliation Operations (#125)

- **Inspecting and reconciling local workloads:** Operators inspect active, interrupted, failed, canceled, and orphaned workspace workloads via `GET /api/v1/workstation/workloads` or trigger explicit reconciliation via `POST /api/v1/workstation/workloads/reconcile` (authenticated with loopback `X-Darkmatter-Workstation-Token`). Local workload observation files are persisted atomically (`0600`) at `<os.UserConfigDir()>/darkmatter/workstation-workloads.json` only in writable local interactive mode (never inside Git repositories, and completely disabled in `--read-only`, `--fixture`, `--snapshot`, and remote-view modes).
- **Crash, restart, and reboot recovery:** On Darkmatter restart, `newWorkstationRuntime` reconciles persisted observations immediately against the current OS boot ID (`DetectOSBootID`) and live OS process groups (`osProcessInspector`). After an OS reboot or vanished process, records reconcile truthfully to `interrupted` (`killed_after_reboot` / `process_vanished_after_restart`) and are never implicitly re-executed. Surviving verified child process groups from a prior process crash surface as `orphaned` with verified PID/PGID/RSS telemetry and can be explicitly cleaned up via `POST /api/v1/workstation/workloads/{id}/reap` or `/cancel` with matching repository scope.
- **Bounded retries & authority boundaries:** Retries are opt-in (`restart_policy: "never"` by default; `on_failure_safe_only` capped at `MaxRetries <= 5`), never auto-retry ambiguous external effects, and halt immediately on deadline expiry (`failed`/`deadline_exceeded`), paused rule, or authority revocation/expiry. Darkmatter never runs a local scheduler or lease authority; Decapod custody and Pincher/Amnion execution remain authoritative.

## Demand-Driven Resource Governance, Visibility Suspension & Reclaim Operations (#124)

- **Inspecting live workstation resource posture:** Operators and automated checks inspect truthful measured runtime state via `GET /api/v1/workstation/resources` (with loopback `X-Darkmatter-Workstation-Token`), exposing process PID, goroutine count, OS open file descriptors, Go heap allocation, single-supervisor child process tree counts (active PTY sessions + shared Pincher child), active SSE stream count, in-flight snapshot count, bounded event-bus queue depth/drops, and server derived cache footprints without starting dormant subsystems or fabricating metrics.
- **Explicit non-destructive pressure reclaim:** Invoking `POST /api/v1/workstation/resources` flushes derived server caches (`hotCache`, `sceneCache`, `govTrajCache`, manifold caches), prunes exited terminal scrollback buffers, expires stale WebSocket tickets, and runs Go GC while keeping all running user terminal sessions alive and interactive (`active_work_preserved: true`). Frontend visibility suspension (`document.hidden === true`) automatically suspends SSE streams, polling timers, spacetime playback, 3D WebGL2 loops, and native isolated browser rendering and trims non-active frontend derived caches without terminating backend PTY processes.
- **Process-tree teardown hygiene:** Both terminal PTYs (`Setsid: true`) and the shared local Pincher bridge (`Setpgid: true`) isolate child processes in dedicated POSIX process groups and reap `-pgid` (`SIGTERM -> SIGKILL`) on explicit session termination or server shutdown (`Bridge.Close()`, `Manager.Close()`), preventing orphan descendants or leaked WebSocket writer goroutines.

## Boot-to-Work Daily-Driver Qualification & Shutdown Hygiene (#128)

- **Repeatable local & installed-package qualification:** Operators and release engineers qualify either the built source candidate or an exact installed Apple silicon Homebrew release via `node tests/engineering/daily-driver-qualify.mjs [--bin /opt/homebrew/bin/darkmatter]`. Runs execute exclusively against disposable synthetic Git+Decapod repositories and isolated `HOME`/`XDG_CONFIG_HOME` directories, never touching real repositories or triggering live Stripe payments, and verify bounded `SIGTERM` shutdown with zero surviving child PTY process groups (`PGID`) and zero orphan loopback listening sockets.
- **Headless operation & rollback hygiene:** Local repositories remain operable without launching `Darkmatter.app` or signing in (`darkmatter query`, `darkmatter tui`, `darkmatter --export-projection`). Homebrew Cellar versions allow rolling back or reinstalling cleanly followed by `darkmatter components --json` integrity verification; automated qualification outputs always record `human_daily_use_evaluation.founder_adoption_claimed: false` so technical qualification is never conflated with human daily-use sign-off.

## Local Projection Cache & Background Pre-Warmer Operations

- **Storage & eviction hygiene:** In local interactive server mode (default `darkmatter` without `--read-only`, `--fixture`, `--snapshot`, `-export-projection`, or `--remote-view-config`), Darkmatter stores gzip-compressed, content-addressed projection caches under `<repo>/.decapod/data/darkmatter-cache/` for repositories with an existing writable `.decapod/data/` directory (already ignored by `.gitignore`) and falls back to `<os.UserCacheDir()>/darkmatter/projections/<repo-hash>/` for non-Decapod repositories. Entries are written atomically via temp file + rename (`0600`), bounded to `128` entries and `64 MiB` per repository cache directory via oldest-mtime LRU eviction, and invalidated automatically on commit SHA, tree SHA, schema version, extractor version, or `decapod.db` / `governance.json` / `.git/HEAD` changes. Deleting `darkmatter-cache/` at any time is safe and only causes a cold recompute on the next read.
- **Strict read-only isolation:** Launching with `--read-only`, `-export-projection`, `--fixture`, `--snapshot`, or `--remote-view-config` disables both disk projection caching and the startup pre-warmer, guaranteeing zero writes inside repository trees or user cache directories.
- **Startup pre-warmer lifecycle:** In interactive mode, `StartProjectionPrewarmer` runs a single low-priority goroutine (concurrency `1`, `150 ms` startup delay, `25 ms` inter-repo yield, max `32` repos) to warm structural projections (`mesh`, `history`, `overlay`, `metrics`) on disk and terminates deterministically via context cancellation during server shutdown.

## Autonomous Dependency Cascade Receiver & Release Emitter Operations (Phase 2)

- **Tier 3 cascade receiver (`.github/workflows/cascade-upgrade.yml`, `scripts/cascade-upgrade-deps.py`):** Triggered automatically by `repository_dispatch` (`upstream-release-published`) from `DecapodLabs/homebrew-tap` or manually via `workflow_dispatch` (`dry_run`, `target_version`) under concurrency group `cascade-upgrade-deps` (`cancel-in-progress: false`). Operators run `python3 scripts/cascade-upgrade-deps.py --dry-run --json` locally at any time to inspect live upstream convergence across `DecapodLabs/{decapod,pincher,amnion,memoria}`, annotated-tag commit SHAs, `crates.io` status, and Pincher's embedded `decapod_kernel`. Exit code `2` (`waiting_on_diamond`) and exit code `3` (`waiting_on_upstream`) surface clear GitHub Step Summaries without triggering false-red CI alarms; exit code `4` (`downgrade_refused`) fails loudly without editing files. When all four upstream releases converge and satisfy the diamond invariant, the workflow applies deterministic updates to `scripts/build-release.sh` and bounded runtime pins in `.decapod/managed/specs/INTERFACES.md`, verifies `bash scripts/check-runtime-freshness.sh --check-upstream-latest`, `python3 -m unittest discover -s scripts -p 'test_*.py' -v`, `go test -p=1 -count=1 ./...`, and `node --test web/darkmatter-ui.test.mjs`, and opens or updates a single idempotent PR on `cascade/deps-upgrade` with auto-merge requested when repository settings permit.
- **Tier 3 -> Tier 4 release cascade emission (`.github/workflows/emit-release-cascade.yml`):** On `release: types: [published]` (or manual `workflow_dispatch`), dispatches `upstream-release-published` to `DecapodLabs/homebrew-tap` when `CASCADE_APP_ID`/`CASCADE_APP_PRIVATE_KEY` or `GH_APP_ID`/`GH_APP_PRIVATE_KEY` is configured; when unconfigured, records a clean `skipped_unconfigured` summary and relies on `DecapodLabs/homebrew-tap`'s scheduled reconciliation poller.
- **Contract reconciliation (`.decapod/config.toml`):** Both workflows are declared `ci_only = true` in `proof.repository_contract.source_coverage` with reconciled `reviewed_sources_digest` and `reviewed_commands_digest`, preserving `build`, `go-test`, and `ui-test` local proofs unchanged.

## Unattended Return-to-Work Inspection & Execution Layer Operations (#139, #127)

- **Headless and terminal briefing inspection:** Operators returning after an unattended window inspect canonical evidence without launching a browser via `darkmatter query --repo <path> --view briefing --since-revision <sha> --window-id <id>` or `darkmatter tui --repo <path> --view briefing`, or interactively via the collapsed-by-default Briefing drawer. Pinned cursors saved in the local continuity journal (`PinnedBriefingCursor`) anchor observation deltas across restarts without duplicating event ledgers or granting authority.
- **Automation lifecycle hygiene:** Darkmatter delegates persistent scheduling, GitHub polling, and wake reconciliation strictly to Clack (`#149`) and Amnion (`#49`). Operators preview rule filters dry-run with zero dispatch/write/cost before enabling rules; UI closure does not pause upstream services or trigger catch-up, whereas host shutdown catch-up qualifies only after host resume per `missed_run_policy`.
- **Execution adapter & warm-layer operation (`docs/runtime-adapters-qualification.md`):** Inspect host/OCI/remote K8s probe readiness via `GET /api/v1/workstation/runtime-adapters`. On macOS (`darwin/arm64`), ensure the configured Linux VM (`Podman machine`, `Docker Desktop`, `Colima`, `OrbStack`, or `Lima`) is running before requesting `oci_confined` workloads; if stopped, Darkmatter fails closed rather than downgrading to `host_process`. Warm content-addressed layers are evicted/rejected when TTL expires, base revision advances, or SHA-256 integrity fails, and cancelled/revoked attempts deterministically clean worktrees, mutable temp directories, and external target locks.

## Exact-Version SHA-256-Verified Decapod CI Controller (`decapod#2675`)

`.github/workflows/decapod-validate.yml` parses the exact `<!-- decapod-release: X.Y.Z -->` pin from `AGENTS.md`, caches strictly by `${{ runner.os }}-decapod-release-v2-${version}`, downloads the exact Linux release tarball and `.sha256` from `DecapodLabs/decapod` GitHub Releases, enforces `sha256sum --check --status` before extraction, and verifies `decapod system version` equals the declared pin (failing closed with `INCOMPATIBLE_CONTROLLER_CONTRACT` on drift or stale cache) instead of floating `cargo binstall`.

## Deterministic Release-Pinned CI Validation

`.github/workflows/decapod-validate.yml` installs `decapod` deterministically by parsing `<!-- decapod-release: X.Y.Z -->` from `AGENTS.md` (failing closed if absent), downloading the matching `decapod-x86_64-unknown-linux-gnu.tar.xz` archive and `.sha256` checksum from `DecapodLabs/decapod` GitHub Releases, verifying integrity with `sha256sum -c`, extracting `~/.cargo/bin/decapod` under a release-bound cache key (`${{ runner.os }}-decapod-release-v2-${{ hashFiles('AGENTS.md') }}`), and asserting `decapod system version` matches the declared release on every run before executing `decapod validate --refresh-specs` and the spec/entrypoint drift check. `.decapod/config.toml` binds `.github/workflows/decapod-validate.yml` via `reviewed_sources_digest` and keeps `source_coverage` mapped to `build`, `go-test`, and `ui-test` without weakening any proof commands.

## Visual & Interaction Regression Qualification (#93)

Reconcile `.decapod/config.toml` `reviewed_sources_digest` to include `scripts/ux-craft-qualify.mjs`, which drives headless Chromium against the deterministic `-fixture` loopback server to capture desktop/mobile screenshots and verify zero unstyled controls, zero WCAG AA contrast failures, zero clipped controls, and zero overlay viewport overflows.

## Mac updates

Test the Mac release selection rules with bash desktop/macos/test-updates.sh. Qualify the package through the normal release process. Check launch flags, recipe drift, failures, version order and air-gap suppression. The updater uses scoped Homebrew fetch and upgrade with automatic global updates and cleanup disabled. If replacement fails or times out, keep the previous window and use its retry action. A changed recipe requires a manual Homebrew update.


## Mac discovery

Choose Project Folder in the application menu also works when no workspace is loaded. Choose the parent of local repositories and relaunch. The scan is one level deep. Explicit source options override the preference. A configured drive that is offline stays selected so a missing volume cannot redirect discovery to unrelated repositories.

## Terminal release checks

Before accepting changes to the terminal dependencies, verify the module checksums with `go mod verify` and review both `go.mod` and `go.sum` alongside the release script and validation workflow. The native build and Go test jobs use an offline module cache. Populate it from the pinned module graph before invoking the controller. The reviewed source digest in `.decapod/config.toml` binds all four inputs. A module change requires a new inventory review even when the proof commands are unchanged.

On macOS and Linux, `internal/tui/terminal_unix_test.go` runs the fixture inside a pseudo-terminal. Verify resize, search, inspection and terminal restoration after both normal quit and interrupt. A deterministic frame alone does not exercise those paths.

## Build, packaging and runtime

On Apple silicon with macOS 14 or newer, install the release using `brew install decapodlabs/tap/darkmatter` and launch `darkmatter`. The default scan root is `~/src`. The formula installs the native app alongside the command-line executable. In an interactive terminal, `startDesktopPresentation` in `cmd/darkmatter/main.go` starts the packaged Swift window from `desktop/macos/DarkmatterApp.swift`. Closing that window ends the local session. The hosted browser entry offers GitHub sign-in. Inspect desktop authentication separately before claiming parity. A sign-in alone never grants access to shared repository data. Check the client version and bundled runtime integrity with `darkmatter --version` and `darkmatter components --json`. For development, build `./cmd/darkmatter` with CGO disabled. Start `darkmatter --fixture --browser` to check loopback startup with synthetic data. For local review, use `--repo` and `--read-only`. The browser flag is an optional development path.

The release pipeline uses `scripts/build-release.sh` to embed pinned Pincher, Amnion and Decapod binaries. Packaging a native macOS distribution also requires the Swift launcher and Info.plist from `desktop/macos`, the client license and third-party notices. Verify the final archive digest, app signature and `darkmatter components --json` after extraction.

## Investigation boundaries

Returning to All Workspaces mounts one constellation, including from Source and split comparisons. Returning through repository search can restore the prior layout after a fresh read. The gallery label alone cannot establish a successful view transition.

## Service Level Objectives

Use the empirical ceilings in `internal/eval/scale_budget.go` for the synthetic SQLite workload. The production targets include a 100 ms snapshot p95 and 120 ms scene p95. Measure the full workload before making claims about performance.

## Monitoring

Check loopback health at `/api/v1/health` and inspect the snapshot watermark before diagnosing a stalled view. Compare the active checkout and revision against the source pane. Keep diagnostics local and redact repository paths and identifiers before sharing reports.

## Incident Response

When a comparison looks stale, check the selected repository, commit and tree before refreshing. Keep the original checkout and evidence intact. If a release fails verification, stop distribution and return to the last verified artifact. Preserve its manifest and checksum.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Operational/deployment/workflow surfaces (4): `.github/workflows/cascade-upgrade.yml`, `.github/workflows/decapod-validate.yml`, `.github/workflows/emit-release-cascade.yml`, `.github/workflows/release.yml`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `e20c1a9ceec75773d6a92f8bcec975301e545ebeb6835e9430167b5782194125`
- Significant implementation surfaces: `.github/` (4 files), `README.md/` (1 files), `cmd/` (7 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (324 files), `scripts/` (4 files), `tests/` (2 files), `web/` (94 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->

## Mac voice qualification

The app bundle needs both microphone and speech recognition usage descriptions. Verify the built property list and check permission denial and cancellation before claiming hardware coverage. Automated speech doubles verify ordering and review behavior only. On a Mac without on-device language support, keep keyboard input available.
