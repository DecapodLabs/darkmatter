# Installation & Quick Start

Run Darkmatter natively on Apple silicon macOS, open it in your browser, or inspect a repository in your terminal.

---

## Install the Mac App with Homebrew

**Requirements:** Mac · Apple silicon · macOS 14+

```bash
brew install decapodlabs/tap/darkmatter
darkmatter
```

- By default, `darkmatter` scans `~/src` for repositories.
- To change the scanned folder, click the top-right gear or press `⌘,` and choose **Choose project folder…**.
- To open a specific repository directly:
  ```bash
  darkmatter --repo .
  ```
- To inspect a repository without enabling local agent actions:
  ```bash
  darkmatter --repo . --read-only
  ```
- To explore the synthetic **Observatory Core** sample project without touching your own repos:
  ```bash
  darkmatter --fixture
  ```

---

## Open in Your Browser

Prefer zero installation? Open [decapodlabs.ai/darkmatter/](https://decapodlabs.ai/darkmatter/) directly in your browser. You can explore the signed-out public open-source estate immediately or choose **Continue with GitHub** to inspect your own repositories.

---

## Verify Bundled Components

Confirm your installation and verify that bundled components (`Pincher`, `Amnion`, `Decapod`) report `available` and `verified`:

```bash
darkmatter --version
darkmatter components --json
```

Binary releases and archive checksums are published at [DecapodLabs/darkmatter-releases](https://github.com/DecapodLabs/darkmatter-releases/releases).

---

## Automatic & Manual Updates

Starting with `5.2.6`, the Apple silicon Homebrew app checks for compatible releases at launch and hourly:
- When an update is ready, open **ⓘ** for the changelog and press `⌘+R` to install and restart (finish unsaved drafts first).
- Use **Darkmatter → Check for Updates** for a manual check or disable **Fetch Updates Automatically**. Air-gapped, custom, and fixed-port launches automatically skip update checks.
- To upgrade manually via Homebrew:
  ```bash
  brew upgrade decapodlabs/tap/darkmatter
  ```
