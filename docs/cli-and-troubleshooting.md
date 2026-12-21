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

---

## Troubleshooting

### Missing or unverified bundled components
Run `darkmatter components --json` and confirm `Pincher`, `Amnion`, and `Decapod` each report `available` and `verified`. If an upgrade was interrupted, reinstall or upgrade via Homebrew:
```bash
brew upgrade decapodlabs/tap/darkmatter
```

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
