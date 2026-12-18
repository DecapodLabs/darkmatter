<h1 align="center">Darkmatter</h1>

<p align="center"><strong>Explore your codebase in 3D. Travel through Git history. See what your agents actually verified.</strong></p>

<p align="center">
  <a href="https://decapodlabs.ai/darkmatter/"><strong>Open in your browser</strong></a> ·
  <a href="https://decapodlabs.ai/#darkmatter-film">Watch the film</a> ·
  <a href="https://github.com/DecapodLabs/darkmatter-releases/releases/latest">Download for Mac</a> ·
  <a href="LICENSE">MIT</a>
</p>

## Install with Homebrew

On **Apple silicon running macOS 14 or later**, run these two commands to install Darkmatter and open the desktop app.

```sh
brew install decapodlabs/tap/darkmatter
darkmatter
```

Already installed? Run `brew upgrade decapodlabs/tap/darkmatter`. The [Homebrew formula](https://github.com/DecapodLabs/homebrew-tap/blob/main/Formula/darkmatter.rb) installs the native app, CLI and bundled runtimes. Local exploration is free and works offline without an account.

[![Darkmatter Mesh showing Observatory Core, with two modules highlighted in a dependency cycle](docs/images/observatory.png)](https://decapodlabs.ai/darkmatter/)

<p align="center"><em>Observatory Core · A synthetic project with 12 modules, 18 links and one circular dependency.</em></p>

## Follow a change from architecture to evidence

Suppose a change to `domain/metrics` breaks `domain/graph`. You want to know why a metrics change reached the graph, when that dependency appeared, and whether anyone tested the affected revision.

| **Matrix** · Which modules depend on each other? | **Spacetime** · When did that relationship appear? |
| --- | --- |
| [![Matrix highlighting the two reciprocal imports between graph and metrics](docs/images/matrix.png)](docs/images/matrix.png) | [![Spacetime displaying successive revisions of the Observatory Core dependency graph](docs/images/spacetime.png)](docs/images/spacetime.png) |
| Select **Matrix** or press <kbd>2</kbd>. The two red cells sit on opposite sides of the diagonal. Each module imports the other. | Select **Spacetime** or press <kbd>3</kbd>. Step through earlier commits and compare the same pair of modules. |

On your own checkout, open **Source** to inspect the import and the patch that introduced it. Then open **Custody** to see which task and checks apply to that commit. A passing check for a later revision leaves the earlier change unverified.

Darkmatter shows when an analysis is incomplete. If a scan reached a file or byte limit, a missing edge alone cannot tell you that two modules are independent.

## Open a workspace

Darkmatter looks for repositories under `~/src` by default. To inspect the current project without enabling local agent actions, run this from its directory.

```sh
darkmatter --repo . --read-only
```

| Start with | Command |
| --- | --- |
| Built-in demo, no project required | `darkmatter --fixture --browser` |
| A checkout in your browser | `darkmatter --repo . --read-only --browser` |
| Two projects in the repository chooser | `darkmatter --repos ../api,../web --read-only` |
| A directory of Decapod repositories | `darkmatter --scan ~/projects --read-only` |
| A saved snapshot | `darkmatter --snapshot ./snapshot.json --read-only` |
| A local server without a window | `darkmatter --repo . --read-only --no-open` |

Browser mode uses the local server at [127.0.0.1:3000](http://127.0.0.1:3000) by default. Press <kbd>Ctrl</kbd> + <kbd>C</kbd> in the terminal to stop it.

### What Git and Decapod each show you

Git provides the files, commits and changes behind the map. [Decapod](https://github.com/DecapodLabs/decapod) adds the work behind those changes, including the original intent, agent activity, decisions and verification records.

Each checkout keeps its local records in `.decapod/data/decapod.db`. Pushing a Git branch leaves that database on your machine. Keep snapshots, credentials and local work records out of version control.

### Stay in the terminal

```sh
darkmatter tui --repo .
darkmatter tui --fixture --view proofs --once
```

Use `overview`, `capsules`, `agents`, `blockers`, `specs` or `proofs` with `--view`. The `--once` option prints a single frame and exits.

<details>
<summary><strong>Verify your installation</strong></summary>

```sh
darkmatter --version
darkmatter components --json
```

Check that Pincher, Amnion and Decapod each report `available` and `verified`. The [binary releases](https://github.com/DecapodLabs/darkmatter-releases/releases) include the archive checksums and a manifest identifying the source revision and bundled components.

</details>

## Contributing

Read the [client specifications](.decapod/managed/specs/README.md) for the product boundaries and verification requirements. Start with the [CLI](cmd/darkmatter/main.go), [repository analysis](internal/manifold), [HTTP server](internal/server) or [browser workspace](web/morphogenesis).

[Report a bug](https://github.com/DecapodLabs/darkmatter/issues/new) with your version, view, viewport size and a reproducible example using synthetic data.

Darkmatter is [MIT licensed](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.md) for bundled components.
