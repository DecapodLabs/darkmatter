# CLI Reference & Troubleshooting

## Primary CLI Flags

| Flag | Description |
|---|---|
| `--repo <path>` | Focus a specific local repository checkout. |
| `--repos <csv>` | Comma-separated list of local repository paths to inspect together. |
| `--scan <dir>` | Scan immediate child directories for `.decapod/data/decapod.db` (defaults to the saved Mac project folder or `~/src`). |
| `--scan-dirs <csv>` | Comma-separated directories to scan (env: `DARKMATTER_SCAN_DIRS`). |
| `--fixture` | Serve the built-in deterministic demonstration fixture (watermarked `OFFLINE FIXTURE`). |
| `--snapshot <file>` | Replay a saved read-only JSON snapshot file (env: `DARKMATTER_SNAPSHOT`). |
| `--read-only` | Disable the scoped local Amnion/Pincher action boundary and serve strictly read-only observation. |
| `--air-gap` | Enforce Sovereign Air-Gap mode (zero external network egress, disables online cloud connectors and update checks; env: `DARKMATTER_AIR_GAP`). |
| `--air-gap-bundle <path>` | Path to an offline sync archive/manifest for SHA-256 verification in air-gap mode (env: `DARKMATTER_AIR_GAP_BUNDLE`). |
| `--sovereign-region <id>` | Explicit regional residency badge for Sovereign Air-Gap mode (env: `DARKMATTER_SOVEREIGN_REGION`). |
| `--group <file>` | Path to a `decapod.federation.group.v1` JSON manifest for Company Constellation view (env: `DARKMATTER_GROUP_MANIFEST`). |
| `--remote-view-config <file>` | Path to a `darkmatter.remote_view.v1` JSON config enabling opt-in fail-closed remote authenticated read-only view. |
| `--addr <host:port>` | Loopback listen address (default `127.0.0.1:3000`). Non-loopback binds are refused unless enabled by `--remote-view-config`. |
| `--port <n>` | Loopback port override (binds `127.0.0.1:<n>`). |
| `--browser` | Open the loopback URL in the default browser instead of the native macOS desktop window. |
| `--no-open` | Serve loopback HTTP only without launching the native desktop window or browser. |
| `--export-projection` | Compute a composable structural projection bundle JSON for accepted HEAD to stdout and exit (strictly read-only, no server). |
| `--rev <sha>` | Target accepted Git revision for `--export-projection` (defaults to accepted default-branch HEAD). |
| `--version` | Print the installed Darkmatter version and bundled component provenance, then exit. |

---

## Subcommands

### `darkmatter components [--json]`
Inspect bundled `Pincher`, `Amnion`, and `Decapod` availability, versions, licenses, and SHA-256 verification status.

### `darkmatter amnion [--repo <path>]`
Launch the bundled Amnion terminal interface scoped to a local repository checkout.

### `darkmatter tui [flags]`
Open the read-only terminal workspace. Accepts at most one source flag (`--repo <path>`, `--fixture`, or `--snapshot <file>`), plus:
- `--view <name|1-6>` — Initial view (`overview`, `capsules`, `agents`, `blockers`, `specs`, or `proofs`).
- `--once` — Render a single deterministic frame to stdout and exit.
- `--width <n>` / `--height <n>` — Override terminal dimensions for deterministic rendering.

### `darkmatter query [flags]`
Run a strictly read-only local repository or fixture observation query with deterministic machine-readable JSON (`darkmatter.local_query.v1`) on `stdout` and all diagnostics/warnings separated onto `stderr`. Works offline even on plain Git checkouts without `.decapod/data/decapod.db`, makes zero network requests, and never modifies the checkout.

- `--repo <path>` — Local Git checkout to inspect (mutually exclusive with `--fixture`).
- `--fixture` — Query the built-in synthetic demonstration fixture (explicitly marked `"fixture": true`).
- `--rev <sha>` — Explicit Git revision (defaults to accepted default-branch `HEAD`; resolves to full 40-hex commit and tree SHAs).
- `--view <name>` — Observation slice: `summary`, `components`, `dependencies`, `governance`, `proofs`, or `all` (default `all`).
- `--component <id>` — Filter to one exact component ID.
- `--limit <n>` — Bound each returned collection (`1..200`, default `50`), reporting exact totals and truncation flags.
- `--require-session` — Require a valid local GitHub sign-in session (`--session-file` / `DARKMATTER_CLOUD_SESSION_FILE`). Fresh unauthenticated sessions exit with code `5` and emit zero project data.

**Exit codes:** `0` success, `1` read error, `2` invalid flags/path/revision syntax, `3` ambiguous revision abbreviation, `4` revision or component not found, `5` unauthenticated session (`--require-session`).

```bash
# Offline query on a checkout with or without .decapod/
darkmatter query --repo /path/to/repo --rev HEAD --limit 50

# Synthetic fixture query (structured JSON on stdout, fixture notice on stderr)
darkmatter query --fixture --view proofs --limit 20
```

---

## Reproducible Fixtures & Release Parity Verification

### Lantern Audio Deterministic Reset & Replay (Fixture)
Replay the zero-network synthetic Lantern Audio download-pause regression from a clean disposable checkout (seeds `1` and `2`, including reordered inputs, an unrelated commit, an independent 48 kHz impulse oracle, and a wrong-pause-rule negative control) and verify against the independently derived expected-results manifest (`tests/engineering/lantern-audio-expected.json`):

```bash
node tests/engineering/replay-lantern.mjs
```

All fixture records remain explicitly marked (`"fixture": true`) and separate measured 48 kHz impulse playback from static imports and deployment references.

### Boot-to-Work Daily-Driver Qualification (`#128`)
Run the repeatable boot-to-work qualification suite against either the built source candidate or the installed Apple silicon Homebrew binary (`darkmatter.daily_driver_qualification.v1`). It exercises offline CLI/TUI zero-GUI operation, loopback boot timing, Headless Chrome keyboard palette/PTY/browser flows, opt-in two-harness execution (`#130`) with unknown cost and redacted `dm-ref:v1:...` references, Darkmatter Pro checkout handoff (`purchase_contract=darkmatter_pro&source=desktop`, zero live payments), air-gap/expired/revoked-scope denial and recovery, restart continuity, and bounded `SIGTERM` process-tree and socket cleanup:

```bash
# Run against the current source candidate (builds fresh binary into a temp directory):
node tests/engineering/daily-driver-qualify.mjs --mode quick

# Run against the exact installed Homebrew native package:
node tests/engineering/daily-driver-qualify.mjs --bin /opt/homebrew/bin/darkmatter --target installed_homebrew

# Run the canonical Go + UI test suites that include the integrated #128/#130 qualification tests:
go test -p=1 -count=1 ./...
node --test web/darkmatter-ui.test.mjs tests/engineering/daily-driver-qualify.test.mjs
```

Automated qualification verifies synthetic boot-to-work contracts and clean resource recovery only; actual human daily-driver evaluation and friction logs are tracked separately and never inferred from scripted runs.

### Release Archive Homebrew Parity Verification
Verify any built release tarball and `release-manifest.json` (`darkmatter.release.v1`) against `Formula/darkmatter.rb` expectations (`darkmatter`, `Darkmatter.app/`, `THIRD_PARTY_NOTICES.md`, `LICENSE`, and zero unqualified stray binaries):

```bash
scripts/build-release.sh --verify-archive dist/darkmatter_<ver>_darwin_arm64.tar.gz --manifest dist/release-manifest.json --os darwin
```

---

## Troubleshooting & Recovery Paths

### Missing or unverified bundled components
Run `darkmatter components --json` and confirm `Pincher`, `Amnion`, and `Decapod` each report `available` and `verified`. If an upgrade was interrupted, reinstall or upgrade via Homebrew:
```bash
brew upgrade decapodlabs/tap/darkmatter
```

### Offline, expired session, or revoked remote scope
- **Local repositories:** Local Git and `.decapod/data/decapod.db` inspection continues working completely offline (`--air-gap` blocks external cloud routes with HTTP `403 unsupported_in_air_gap` while keeping local snapshots, diffs, and cross-harness read-only inspection functional).
- **Expired or revoked hosted/remote-view token:** Darkmatter fails closed (`401` on expired/revoked tokens, `403` on out-of-scope repositories) and never falls back to stale cached authority or exposes other repositories. Re-authenticate via **Settings -> Darkmatter Pro & Billing** (or replace the `--remote-view-config` bearer token) to recover access cleanly.
- **Restart or OS reboot continuity:** After restarting Darkmatter, prior workstation session tokens return `401` until the UI mints a fresh loopback session token. Previously running terminal sessions reconcile truthfully as `interrupted` (or `killed_after_reboot` when `kern.boottime` changes) with `implicit_rerun_blocked: true`; open a fresh shell explicitly rather than expecting automatic command re-execution.

### Wrong project directory scanned on launch
Click the top-right gear icon (or press `⌘,`), choose **Choose project folder…**, and select your preferred source directory—or launch explicitly with `darkmatter --repo /path/to/repo`.

### Loopback bind refused
Darkmatter binds strictly to `127.0.0.1`, `localhost`, or `::1` by default. Pass `--addr 127.0.0.1:<port>` or `--port <port>`, or configure an explicit `--remote-view-config` if you intend to expose an authenticated read-only view.

### Air-gapped or custom launches skip updates
Automatic update checks are intentionally disabled when running with `--air-gap`, custom builds, or fixed-port launches. Upgrade manually with `brew upgrade decapodlabs/tap/darkmatter`.

### Reporting a Bug
Open an issue at [DecapodLabs/darkmatter/issues](https://github.com/DecapodLabs/darkmatter/issues/new) with:
- Your `darkmatter --version` output
- Active view (`Mesh`, `Matrix`, `Spacetime`, `Source`, `Custody`, or `TUI`)
- Window/viewport size
- A minimal reproduction (using `--fixture` when possible)
