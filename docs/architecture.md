# Architecture

Darkmatter is a pure-Go loopback server that embeds its browser workspace directly into the binary and inspects Git repositories and Decapod custody databases strictly read-only.

---

## System Overview

```text
+----------------------------------------------------------------------+
|  Darkmatter Binary (cmd/darkmatter)                                  |
|                                                                      |
|  +------------------------+      +--------------------------------+  |
|  | Loopback HTTP Server   | ---> | Embedded Browser Workspace     |  |
|  | (internal/server)      |      | (web/embed.go,                 |  |
|  | 127.0.0.1:<port>       |      |  web/morphogenesis/)           |  |
|  +-----------+------------+      | Mesh · Matrix · Spacetime ·    |  |
|              |                   | Source · Custody · Amnion      |  |
|              v                   +--------------------------------+  |
|  +------------------------+                                          |
|  | Snapshot & Manifold    |      +--------------------------------+  |
|  | - internal/manifold    | ---> | Read-Only Terminal UI          |  |
|  | - internal/localgit    |      | (internal/tui)                 |  |
|  | - internal/sqliteadapter      | Overview · Capsules · Agents · |  |
|  | - internal/snapshot    |      | Blockers · Specs · Proofs      |  |
|  +-----------+------------+      +--------------------------------+  |
|              |                                                       |
|              v (optional, disabled in --read-only / --fixture)       |
|  +----------------------------------------------------------------+  |
|  | Bundled Runtime & Amnion Bridge                                |  |
|  | (internal/bundle, internal/amnionbridge)                       |  |
|  | SHA-256 verified Pincher · Amnion · Decapod                    |  |
|  +----------------------------------------------------------------+  |
+----------------------------------------------------------------------+
         |                                      |
         v (read-only)                          v (opt-in account)
  Local Git checkout &                  Decapod Cloud / Darkmatter Pro
  .decapod/data/decapod.db              (internal/cloudaccount)
```

---

## Core Components

### 1. CLI & Loopback Server (`cmd/darkmatter`, `internal/server`)
- Binds strictly to loopback (`127.0.0.1`, `localhost`, or `::1`) by default and refuses non-loopback addresses unless an explicit, fail-closed `--remote-view-config` is supplied.
- Serves the embedded browser workspace, structural projections, read-only snapshots, and (when enabled) the local Amnion bridge.
- Supports sovereign air-gap execution (`--air-gap`, `--air-gap-bundle`, `--sovereign-region`), disabling online cloud connectors and external update checks.

### 2. Embedded Browser Workspace (`web/embed.go`, `web/morphogenesis/`)
- Built with vanilla ES modules and embedded directly into the Go binary—no runtime Node.js or external CDN dependencies are required to run locally.
- Renders the WebGL2 3D **Mesh**, **Matrix**, **Spacetime**, **Source**, and **Custody** views alongside the **Amnion** prompt/voice overlay.
- Preserves selected revision identity across views so switching between topology, source, and custody never silently mixes evidence from different commits.

### 3. Structural Analysis & Git Manifold (`internal/manifold`, `internal/localgit`)
- Parses local Git history, module layouts, and import edges across revisions to build the dependency graph and Spacetime strata.
- Exports deterministic, composable structural projection bundles via `darkmatter --export-projection --repo <path> [--rev <sha>]` without starting a server.
- Discloses scan boundaries honestly whenever a repository exceeds file or byte limits.

### 4. Read-Only Custody & Snapshot Projections (`internal/sqliteadapter`, `internal/snapshot`, `internal/scene`)
- Reads local Decapod SQLite databases (`.decapod/data/decapod.db`) strictly read-only—zero repository writes during inspection.
- Powers both the browser workspace and the terminal UI (`internal/tui`) from the same snapshot contract, including deterministic `--fixture` and `--snapshot` replay modes.

### 5. Bundled Runtime & Amnion Bridge (`internal/bundle`, `internal/amnionbridge`)
- Verifies bundled `Pincher`, `Amnion`, and `Decapod` binaries against embedded SHA-256 digests (`darkmatter components --json`).
- Automatically disables the local action boundary whenever Darkmatter runs with `--read-only`, `--fixture`, `--snapshot`, or `--remote-view-config`.

### 6. Local vs. Hosted Permission Boundary (`internal/cloudaccount`)
- Solo local inspection requires no sign-in and keeps `.decapod/data/decapod.db` strictly on your machine.
- When signed in to Darkmatter Pro / Decapod Cloud, repository access and Observer vs. Contributor permissions are enforced at the service boundary.
