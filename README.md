<p align="center">
  <a href="https://decapodlabs.ai/"><img src="docs/images/darkmatter.png" width="780" alt="Darkmatter by Decapod Labs — Know your software."></a>
</p>

<h1 align="center">Know your software.</h1>

<p align="center"><strong>Scale autonomous engineering without losing control of your software.</strong></p>

<p align="center">
  Navigate your engineering estate in 3D. Rewind architecture through Git history.
  Inspect what your agents changed, the decisions they recorded, and the evidence available for the exact revision.
</p>

<p align="center"><strong>Open source. Free locally. Shared team custody from $50/month per Contributor, per enrolled repository.</strong></p>

<p align="center">
  <a href="https://decapodlabs.ai/darkmatter/"><strong>Explore Darkmatter</strong></a> ·
  <a href="#install"><strong>Install free</strong></a> ·
  <a href="https://decapodlabs.ai/#pricing"><strong>Get Darkmatter Pro</strong></a> ·
  <a href="https://decapodlabs.ai/#darkmatter-film">Watch the film</a> ·
  <a href="https://decapodlabs.ai/docs/darkmatter/">Documentation</a>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-238636?style=flat-square" alt="MIT license"></a>
  <a href="https://github.com/DecapodLabs/darkmatter-releases/releases/latest"><img src="https://img.shields.io/github/v/release/DecapodLabs/darkmatter-releases?style=flat-square&amp;label=Mac%20release" alt="Latest Mac release"></a>
  <a href="https://github.com/DecapodLabs/homebrew-tap"><img src="https://img.shields.io/badge/Homebrew-Apple%20silicon-FBB040?style=flat-square&amp;logo=homebrew&amp;logoColor=black" alt="Homebrew for Apple silicon"></a>
</p>

[![Darkmatter spatial workspace: Observatory Core, with a reciprocal dependency highlighted](docs/images/observatory.png)](https://decapodlabs.ai/darkmatter/)

<p align="center"><em>Observatory Core — an inspectable synthetic project. Explore it directly in your browser, without creating an account.</em></p>

## When your agents ship faster than you can read

The number of agents running tells you very little about the state of your software.

Darkmatter gives engineers and technical leaders a way to inspect the engineering estate itself. Find the module that changed, follow its dependencies, rewind to the revision where a problem appeared, and examine the available evidence for the change. When verification is missing, partial, or belongs to another revision, that distinction matters.

| As an engineering leader, I need to know… | In Darkmatter |
| --- | --- |
| What software do we own, and how is it connected? | Navigate repositories, modules and dependencies across the estate. |
| What changed, when, and where did the change originate? | Rewind architecture through Git history and inspect the exact source and patch. |
| What work are humans and agents performing? | Inspect available Decapod task custody, agent activity, decisions and recorded evidence. |
| What was actually verified? | Inspect verification records against the selected revision rather than assuming a green check applies everywhere. |
| Can the next engineer or agent pick up the work? | Enroll a repository in Darkmatter Pro for authorized shared Decapod custody across people and machines. |

### Three foundations, one engineering vision

| Project | Purpose |
| --- | --- |
| [**Decapod**](https://github.com/DecapodLabs/decapod) | Fleet coherence. A governance kernel for intent, work ownership, isolated execution and commit-bound proof. |
| [**Memoria**](https://github.com/DecapodLabs/memoria) | Shared knowledge. A Git-native knowledge database for retaining what agents learn across sessions, models and providers. |
| **Darkmatter** | Spatial engineering. A navigable workspace for understanding repositories, architecture, history and the evidence behind engineering work. |

Git supplies source and history. Decapod supplies governance and custody. Memoria is a separate open-source knowledge system; adaptable native Memoria integration into Darkmatter is a direction of development, not a capability claimed for the current binary. Each project is independently useful.

## Install

**macOS 14+ · Apple silicon · Homebrew**

```sh
brew install decapodlabs/tap/darkmatter
darkmatter
```

Or [download the release archive and checksums](https://github.com/DecapodLabs/darkmatter-releases/releases/latest). The Homebrew distribution includes verified Pincher, Amnion and Decapod components.

Darkmatter discovers projects in `~/src` by default. Choose a different project folder in Settings, or open a checkout directly:

```sh
darkmatter --repo .
```

| Start here | Command |
| --- | --- |
| Explore a deterministic sample | `darkmatter --fixture` |
| Inspect a checkout without agent actions | `darkmatter --repo . --read-only` |
| Open the local workspace in a browser | `darkmatter --repo . --browser` |
| Enforce air-gap mode | `darkmatter --repo . --air-gap` |
| Inspect in the terminal | `darkmatter tui --repo .` |

No account is required for offline local inspection. Plain Git repositories are useful immediately; Decapod records enrich the available custody and proof views when present.

No installation? [Open the web workspace](https://decapodlabs.ai/darkmatter/) to explore the public preview. Choose **Continue with GitHub** when you want to inspect repositories you are authorized to access.

## The spatial engineering plane

| Mesh & Constellation | Matrix |
| --- | --- |
| [![Darkmatter mesh displaying module dependencies](docs/images/observatory.png)](docs/images/observatory.png) | [![Matrix exposing reciprocal dependencies](docs/images/matrix.png)](docs/images/matrix.png) |
| Navigate repositories and architecture spatially. Follow relationships from the estate to the module. | See which modules depend on each other, including reciprocal dependencies and cycles. |

[![Spacetime showing the evolution of repository dependencies across successive Git revisions](docs/images/spacetime.gif)](docs/images/spacetime.png)

**Spacetime** lets you navigate architectural evolution through Git history. Move between revisions, identify when a dependency appeared, then inspect the relevant source and custody. [Still frame](docs/images/spacetime.png).

- **Source:** Inspect the files, imports and patches at the selected revision.
- **Custody:** Inspect available Decapod tasks, decisions, agent activity and verification evidence applicable to that revision.
- **Amnion:** Ask questions from the workspace by text or voice. Review dictated text before sending; playback and recognition depend on the active platform and permissions.
- **Terminal:** Inspect Overview, Capsules, Agents, Blockers, Specs and Proofs without leaving the command line.

Darkmatter reports scan limitations. If a repository scan hits a file or byte boundary, the absence of an edge does not prove the absence of a dependency. A passing check on one commit is not proof of another. Darkmatter presents evidence; Decapod establishes governance authority.

[Trace your first investigation](docs/first-investigation.md) · [Views and navigation](docs/views-and-navigation.md) · [Amnion and TUI](docs/amnion-and-tui.md)

## From observatory to engineering workstation

The accepted `main` branch extends Darkmatter into an AI-native engineering workstation. The following capabilities have landed in source; consult the current release notes before assuming they are available in your installed package:

- **Composable workspace:** Tabs, splits, focus mode, keyboard-driven navigation and a command palette that preserves terminal and text-input focus.
- **Repository-scoped terminal:** A real PTY associated with the active canonical checkout. Ordinary shell activity does not establish Decapod proof.
- **Isolated native browser:** External pages run in a separate, non-persistent macOS web view without privileged Darkmatter IPC. Authentication and checkout hand off to the system browser.
- **Return to work:** Restore eligible workspace layout and obtain an evidence-based briefing on what changed since a pinned observation. Missing coverage, failed checks, stale proof and unresolved obligations remain distinct.
- **Execution environments:** Probe available local, OCI and explicitly authorized remote runtimes; reject unavailable isolation instead of silently falling back. Reuse verified immutable layers without reusing credentials, conversations or mutable task state.
- **Machine-readable observation:** The read-only `darkmatter query` command gives agents bounded JSON observations against an exact Git revision.

These are local workstation capabilities and integration surfaces, not a claim that every upstream automation, knowledge or remote runtime is configured. The automation proxy fails closed when its upstream authority is unavailable.

[Source: workstation PR #131](https://github.com/DecapodLabs/darkmatter/pull/131) · [Return-to-work and execution layers PR #147](https://github.com/DecapodLabs/darkmatter/pull/147) · [CLI reference](docs/cli-and-troubleshooting.md)

**Release status:** The published Homebrew and binary release is [v5.2.10](https://github.com/DecapodLabs/darkmatter-releases/releases/tag/v5.2.10). The workstation features above are described separately because accepted source and distributed binaries are different claims.

## Darkmatter Pro — shared engineering custody

A Git push shares code. It does not automatically share the investigation, work ownership, decisions or local Decapod custody database behind that code.

Darkmatter Pro is the hosted shared-repository offering for teams. Explicitly enroll a repository, assign the appropriate people, and give their agents access to shared Decapod custody under the repository's authority boundaries.

| | Darkmatter Local | Darkmatter Pro |
| --- | --- | --- |
| Local repositories and local agents | Unlimited | Unlimited |
| Local spatial workspace and repository inspection | Free | Free |
| Local Decapod governance | Free | Free |
| Shared hosted repository custody | Local records stay local | Explicitly enrolled repositories |
| Collaboration across authorized humans and agents | Local only | Repository-scoped shared access |
| Account required | No for offline local work | Yes for hosted shared custody |

### Transparent pricing

| Seat | Monthly | Annual | Authority |
| --- | ---: | ---: | --- |
| **Contributor** | $50 | $552 | Shared read and authorized task, decision and evidence writes |
| **Observer** | $20 | $220.80 | Read-only shared inspection |

USD, before applicable tax; one seat is one person on one enrolled repository. Each shared repository requires at least one Contributor. Coding agents, sessions, worktrees and devices do not create additional human seats. Model/provider spend remains separate. Paid resource overages are off by default.

Start with a single repository. Expand only where the organization needs shared custody. Local work remains free, without a repository quota or mandatory cloud dependency.

<p align="center">
  <a href="https://decapodlabs.ai/#pricing"><strong>View pricing &amp; get Darkmatter Pro</strong></a> ·
  <a href="https://decapodlabs.ai/contact/"><strong>Talk to Decapod Labs</strong></a>
</p>

Bounded guided setup for the first shared repository is included with Pro, on request. [Teams and Darkmatter Pro](docs/teams-and-darkmatter-pro.md).

## Trust, authority and ownership

- **Local-first:** Inspect local Git checkouts and Decapod records without uploading your source or requiring a cloud account for offline local operation.
- **Explicit authority:** Repository connections, hosted enrollment, external integrations and actions are permissioned. Opening a repository is not consent to purchase, upload or execute.
- **Read-only when requested:** Fixture, snapshot, read-only and remote observation modes do not grant local execution authority.
- **Revision-bound evidence:** Unknown, stale, missing and incomplete evidence must not be elevated to verified outcomes.
- **Your tools, your agents:** Decapod's governance and Memoria's portable knowledge are not tied to a single model provider.

[Trust & Privacy](https://decapodlabs.ai/trust/index.html) · [Architecture](docs/architecture.md) · [Assurance presentation qualification](docs/qualification/assurance-presentation-134.md)

## Navigation and verification

<details>
<summary><strong>Workspace controls</strong></summary>

| Action | Control |
| --- | --- |
| Pan / orbit / zoom | `WASD` / `Q E` / arrow keys |
| Faster / precision movement | `Shift` / `Z` |
| Reset view / return to starting position | `R` / `Shift + R` |
| Select previous or next target | `[` / `]` |
| Inspect / dismiss | `Enter` / `Esc` |
| Mesh / Matrix / Spacetime | `1` / `2` / `3` |
| Ask Amnion | `⌘A` on the canvas |
| Settings / keyboard guide | `⌘,` / `?` |

For current source workstation controls, including the command palette, terminal and isolated browser, see [Views and navigation](docs/views-and-navigation.md).

</details>

<details>
<summary><strong>Update and verify installed components</strong></summary>

```sh
brew upgrade decapodlabs/tap/darkmatter
darkmatter --version
darkmatter components --json
```

Check that Pincher, Amnion and Decapod report `available` and `verified`. The release archive includes checksums and a manifest identifying the bundled components and source revision.

Compatible packaged releases can be checked using **Darkmatter → Check for Updates**. Offline and air-gapped operation skip automatic network update checks.

</details>

## Documentation

| | |
| --- | --- |
| [Installation & quick start](docs/getting-started.md) | [First investigation](docs/first-investigation.md) |
| [Views & navigation](docs/views-and-navigation.md) | [Amnion & terminal workspace](docs/amnion-and-tui.md) |
| [Teams & Darkmatter Pro](docs/teams-and-darkmatter-pro.md) | [CLI reference & troubleshooting](docs/cli-and-troubleshooting.md) |
| [Architecture](docs/architecture.md) | [Client specifications](.decapod/managed/specs/README.md) |
| [Terminal qualification](docs/terminal-qualification.md) | [Execution runtime qualification](docs/runtime-adapters-qualification.md) |

## Build with us

Darkmatter is written in Go with an embedded browser workspace and a native macOS host. Contributions should preserve the project's independent governance, privacy, evidence and authority boundaries.

Start with the [CLI](cmd/darkmatter/main.go), [repository analysis](internal/manifold), [HTTP server](internal/server), or [spatial workspace](web/morphogenesis).

[Report a bug or propose an improvement](https://github.com/DecapodLabs/darkmatter/issues/new). Include the installed version, active view, platform and a reproducible example using synthetic data.

## Support open-source engineering infrastructure

Decapod Labs is building the infrastructure for autonomous engineering without giving up human authority, organizational knowledge or architectural comprehension.

If Darkmatter, Decapod or Memoria helps you, sponsor the work that keeps the foundations open.

<p align="center">
  <a href="https://github.com/sponsors/DecapodLabs"><img src="https://img.shields.io/badge/GitHub_Sponsors-EA4AAA?style=for-the-badge&amp;logo=githubsponsors&amp;logoColor=white" alt="Sponsor Decapod Labs on GitHub"></a>
  &nbsp;
  <a href="https://ko-fi.com/decapodlabs"><img src="https://img.shields.io/badge/Ko--fi-FF5E5B?style=for-the-badge&amp;logo=kofi&amp;logoColor=white" alt="Support Decapod Labs on Ko-fi"></a>
</p>

<p align="center">
  <strong><a href="https://decapodlabs.ai/">Decapod Labs</a></strong> · <a href="https://github.com/DecapodLabs/decapod">Decapod</a> · <a href="https://github.com/DecapodLabs/memoria">Memoria</a>
</p>

Darkmatter is [MIT licensed](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.md) for bundled components.
