<h1 align="center"><img src="docs/images/darkmatter.png" width="100%" alt="Darkmatter · Know your software."></h1>

<p align="center"><strong>Know your software.</strong> Map your codebase in 3D. Rewind a change. See what your agents proved.</p>

<p align="center">
  <a href="https://decapodlabs.ai/darkmatter/"><strong>Open in your browser</strong></a> ·
  <a href="https://decapodlabs.ai/#darkmatter-film">Watch the film</a> ·
  <a href="https://github.com/DecapodLabs/darkmatter-releases/releases/latest">Download for Mac</a> ·
  <a href="LICENSE">MIT</a>
</p>

## Install with Homebrew

**Mac · Apple silicon · macOS 14+**

```sh
brew install decapodlabs/tap/darkmatter
darkmatter
```

Run `darkmatter` to open the Mac app. It looks for projects in `~/src` by default. Click the top-right gear or press **⌘,** and choose **Choose project folder…** to change where it looks on the next launch. To open a specific checkout, run `darkmatter --repo .` from that directory.

Prefer the web? [Open Darkmatter](https://decapodlabs.ai/darkmatter/) and choose **Continue with GitHub**.

[![Darkmatter Mesh showing Observatory Core, with two modules highlighted in a dependency cycle](docs/images/observatory.png)](https://decapodlabs.ai/darkmatter/)

<p align="center"><em>Observatory Core · A synthetic project with 12 modules, 18 links and one circular dependency.</em></p>

## Fly through the workspace

Use **WASD** to pan, **Q / E** to orbit and **↑ / ↓** to zoom. Hold **Shift** for speed or **Z** for precision. **Shift + R** takes you back to the camera position where you started. Press **R** to frame the whole view.

Press **]** or **[** to highlight a target near the center, then cycle forward or back through projected stars or components. **Enter** opens the highlighted repository or inspects the component. **Esc** dismisses the current overlay or target. In the full-screen Mac app, use **Control + Command + F** to leave full screen. Scroll sideways with two fingers to orbit and vertically to zoom.

**Listen back.** Open Amnion with **⌘A** on the canvas. Choose **Dictate** and review the words before pressing **Run**. Choose **Play both** to hear your question followed by Amnion’s answer summary. **Stop** interrupts playback. The Mac app requires on-device recognition. A browser may send speech to its own service and asks first. Playback needs a local voice.

Use **Settings** to set flight and reading speeds for this session or open the web workspace for account management.

Press **⌘A** on the canvas to ask Amnion. In a text field, **⌘A** still selects all text. **?** shows the keyboard guide and the available build identifier.

## Why did a metrics change break the graph?

Start with the two highlighted modules. Follow the arrow from `domain/graph` to `domain/metrics`. Now look for the arrow back.

| **Matrix** · Which modules depend on each other? | **Spacetime** · When did that relationship appear? |
| --- | --- |
| [![Matrix highlighting the two reciprocal imports between graph and metrics](docs/images/matrix.png)](docs/images/matrix.png) | [![Spacetime displaying successive revisions of the Observatory Core dependency graph](docs/images/spacetime.gif)](docs/images/spacetime.png) |
| Select **Matrix** or press <kbd>2</kbd>. The two red cells sit on opposite sides of the diagonal. Each module imports the other. | Select **Spacetime** or press <kbd>3</kbd>. Step through earlier commits and compare the same pair of modules. [Still frame](docs/images/spacetime.png) |

On your own checkout, open **Source** to inspect the import and the patch that introduced it. Then open **Custody** to see which task and checks apply to that commit. A passing check for a later revision leaves the earlier change unverified.

Darkmatter shows when an analysis is incomplete. If a scan reached a file or byte limit, a missing edge alone cannot tell you that two modules are independent.

## What does your teammate’s agent know?

Your agent traces the cycle, records why it exists and verifies a fix. You push the commit. Your teammate pulls the code, but the investigation stays in your local Decapod database.

**Darkmatter Pro** is designed to give your team and its Decapod-powered agents one shared knowledge base per repository. An agent picking up the next task can find the decision, see which revision passed and check what still needs work.

Local Git and Decapod work is free. Paid seats cover the shared repository. **Observers** can read the team’s work. **Contributors** can also record tasks, decisions and evidence.

## Explore your own project

To inspect a checkout without enabling local agent actions, run `darkmatter --repo . --read-only`. To explore a sample project, run `darkmatter --fixture`.

### What Git and Decapod each show you

Git provides the files, commits and changes behind the map. [Decapod](https://github.com/DecapodLabs/decapod) adds the work behind those changes, including the original intent, agent activity, decisions and verification records.

Each checkout keeps its local records in `.decapod/data/decapod.db`. Pushing a Git branch leaves that database on your machine. Keep snapshots, credentials and local work records out of version control.

## Investigate in the terminal

Run `darkmatter tui --repo .` in a project to open a read-only terminal workspace. Try `darkmatter tui --fixture` to explore sample data.

On the main branch, the terminal shows a record list and an evidence inspector side by side. Narrow the window and the inspector opens over the list.

| To | Press |
| --- | --- |
| Move between Overview, Capsules, Agents, Blockers, Specs and Proofs | <kbd>←</kbd> <kbd>→</kbd> or <kbd>1</kbd>–<kbd>6</kbd> |
| Select a record | <kbd>↑</kbd> <kbd>↓</kbd> |
| Filter the current list | <kbd>/</kbd> then type |
| Inspect evidence or return to the list | <kbd>Enter</kbd> or <kbd>Esc</kbd> |
| Refresh or quit | <kbd>r</kbd> or <kbd>q</kbd> |

<details>
<summary><strong>Update and verify your installation</strong></summary>

Starting with 5.2.6, the Apple silicon Homebrew app checks at launch and hourly. When a compatible release is ready, open **ⓘ** for a short changelog and choose **⌘+R**, or press **Command-R** to install it and restart. Finish any unsaved drafts first. The new window starts a fresh session with your supported launch options. With no update ready, **⌘R** reloads the current window.

Use **Darkmatter → Check for Updates** for a manual check or turn off **Fetch Updates Automatically**. Automatic checks contact the official Homebrew tap, fast-forward compatible release metadata and cache the archive. Air-gapped, custom and fixed-port launches skip these checks.

To update manually or upgrade from an older version:

```sh
brew upgrade decapodlabs/tap/darkmatter
darkmatter --version
darkmatter components --json
```

Check that Pincher, Amnion and Decapod each report `available` and `verified`. The [binary releases](https://github.com/DecapodLabs/darkmatter-releases/releases) include the archive checksums and a manifest identifying the source revision and bundled components.

</details>

## Contributing

Read the [client specifications](.decapod/managed/specs/README.md) for the product boundaries and verification requirements. Start with the [CLI](cmd/darkmatter/main.go), [repository analysis](internal/manifold), [HTTP server](internal/server) or [browser workspace](web/morphogenesis).

[Report a bug](https://github.com/DecapodLabs/darkmatter/issues/new) with your version, view, viewport size and a reproducible example using synthetic data.

Darkmatter is [MIT licensed](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.md) for bundled components.
