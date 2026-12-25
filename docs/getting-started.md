# Installation & Quick Start

Run Darkmatter natively on Apple silicon macOS, open it in your browser, or inspect a repository in your terminal.

---

## Install the Mac App with Homebrew

**Requirements:** Mac · Apple silicon · macOS 14+

```bash
brew install decapodlabs/tap/darkmatter
darkmatter
```

- By default, `darkmatter` scans `~/src` (or your saved Mac project folder) for repositories.
- To change the scanned folder, click the top-right gear or press `⌘,` and choose **Choose project folder…**.
- To open a specific repository directly:
  ```bash
  darkmatter --repo .
  ```
- To inspect a repository without enabling local agent actions:
  ```bash
  darkmatter --repo . --read-only
  ```
- To explore the built-in deterministic sample project without touching your own repos:
  ```bash
  darkmatter --fixture
  ```
- To open the loopback workspace in your default browser instead of the native macOS window:
  ```bash
  darkmatter --repo . --browser
  ```

Ready to trace your first change from the demo down to its commit and proof? Continue to **[First Investigation](first-investigation/)**.

---

## Open in Your Browser

Prefer zero installation? Open [decapodlabs.ai/darkmatter/](https://decapodlabs.ai/darkmatter/) directly in your browser. You can explore the signed-out public reference preview immediately—no sign-in required—or choose **Continue with GitHub** to inspect your own repositories.

---

## Verify Bundled Components

Confirm your installation and verify that bundled components (`Pincher`, `Amnion`, `Decapod`) report `available` and `verified`:

```bash
darkmatter --version
darkmatter components --json
```

Binary releases and archive checksums are published at [DecapodLabs/darkmatter-releases](https://github.com/DecapodLabs/darkmatter-releases/releases).

---

## Install Once; Operate Through Any Supported Interface

Darkmatter's graphical workspace is a recommended interface, never a runtime requirement for local governed work. Once installed via Homebrew on Apple silicon, you can stay entirely in your terminal or preferred coding harness without ever opening the macOS window or signing in:

```bash
# Headless machine-readable repository & evidence query (zero network, zero GUI launch)
darkmatter query --repo . --rev HEAD --limit 50

# Read-only terminal workspace (interactive or single deterministic frame)
darkmatter tui --repo . --once --view proofs --width 120 --height 36

# Bundled Amnion terminal interface
darkmatter amnion --repo .
```

**What is bundled vs. separate:**
- **Bundled & SHA-256 verified (`darwin/arm64` Homebrew release):** `darkmatter` CLI/server, `Darkmatter.app` native macOS launcher, `Pincher`, `Amnion`, and `Decapod` (which embeds `Memoria`). Verify with `darkmatter components --json`.
- **Resolved external tools (optional, never bundled):** Your preferred coding agent CLIs (for example `claude-code`, `codex`, or `antigravity`) and any local OCI Linux VM runtime (`Podman`, `Docker Desktop`, `Colima`, `OrbStack`, `Lima`) if you opt into container-isolated workloads. Darkmatter never silently substitutes unverified binaries from `PATH` for bundled governance components.
- **No hidden background services or forced login:** Local inspection works offline with no account, no always-on telemetry collector, and zero automatic uploads.

---

## Automatic & Manual Updates (and Rollback)

Starting with `5.2.6`, the Apple silicon Homebrew app checks for compatible releases at launch and hourly:
- When an update is ready, open **ⓘ** for the changelog and press `⌘+R` to install and restart (finish unsaved drafts first).
- Use **Darkmatter → Check for Updates** for a manual check or disable **Fetch Updates Automatically**. Air-gapped (`--air-gap`), custom, and fixed-port launches automatically skip update checks.
- To upgrade manually via Homebrew:
  ```bash
  brew upgrade decapodlabs/tap/darkmatter
  ```
- **Rollback & clean recovery:** Because Homebrew retains installed versions in the Cellar until cleaned up, you can roll back to a previously installed keg (or reinstall cleanly) and re-verify component digests with `darkmatter --version` and `darkmatter components --json`:
  ```bash
  brew switch darkmatter <previous-version> 2>/dev/null || brew reinstall decapodlabs/tap/darkmatter
  darkmatter components --json
  ```
