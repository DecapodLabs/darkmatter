# Darkmatter

**Map your codebase in 3D. Rewind a change. See what your agents proved.**

Darkmatter is a spatial software observatory and terminal workspace built for engineers and teams working with Git and [Decapod](/docs/decapod/). Instead of reading thousands of lines of diffs in isolation, Darkmatter lets you fly through your repository's module topology, rewind dependency changes across commits, inspect exact patches, and verify which checks actually proved a revision.

![Darkmatter Mesh showing Observatory Core, with two modules highlighted in a dependency cycle](images/observatory.png)

---

## What Git and Decapod Each Show You

- **Git** provides the files, commits, diffs, and structural dependency graph behind the map.
- **Decapod** adds the work behind those changes—original intent, agent activity, decisions, claims, and commit-bound verification records.

Darkmatter combines both into one workspace, available as:
1. **Native Mac app** (`brew install decapodlabs/tap/darkmatter`, Apple silicon, macOS 14+)
2. **Browser workspace** ([decapodlabs.ai/darkmatter/](https://decapodlabs.ai/darkmatter/))
3. **Read-only terminal UI** (`darkmatter tui --repo .`)

---

## Core Views at a Glance

| View | Shortcut | What It Answers |
|---|---|---|
| **Mesh** | `1` | How are repositories and modules connected right now? |
| **Matrix** | `2` | Which modules depend on each other—and where are reciprocal cycles? |
| **Spacetime** | `3` | When did a dependency or architectural change appear across commits? |
| **Source** | Click module / commit | What exact import or patch introduced this change? |
| **Custody** | Open Custody | Which task, agent, and verification checks apply to this exact revision? |
| **TUI** | `darkmatter tui` | Inspect Overview, Capsules, Agents, Blockers, Specs, and Proofs in a terminal. |

---

## Where to Go Next

- **Install in 30 seconds:** [Installation & Quick Start](getting-started/)
- **Run your first walkthrough:** [First Investigation](first-investigation/)
- **Master the controls:** [Views & 3D Navigation](views-and-navigation/)
- **Use voice or terminal mode:** [Amnion & Terminal Workspace (TUI)](amnion-and-tui/)
- **Collaborate with a team:** [Local vs. Darkmatter Pro Teams](teams-and-darkmatter-pro/)
- **Understand the internals:** [Architecture](architecture/)
- **Check CLI flags & updates:** [CLI Reference & Troubleshooting](cli-and-troubleshooting/)
