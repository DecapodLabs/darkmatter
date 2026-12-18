# Architecture

## Mac updates

The Go launcher supplies a workspace-resume marker and canonical replayable flags to the desktop. HomebrewUpdate checks the active keg, recipe and tap on a background queue. DesktopRelease compares numeric versions. The native host delivers version and summary to web/morphogenesis/workspace_shell.js via darkmatter:release so late mounts and open guides can both show an update. The replacement app starts a separate loopback server and replies on a private pipe after page load and a matching health response. Only then may the old app exit.


## Direction
Serve a local-first view of code and engineering evidence.
Keep rendering separate from the authority to run actions.
Treat the selected repository and revision as part of each observation.

## Current Facts
cmd/darkmatter/main.go selects the input and listener.
internal/server hosts the browser surface.
web/embed.go defines the assets compiled into the executable.
internal/sqliteadapter reads local evidence.
internal/manifold derives relationships for the workspace.
internal/manifold/git_browser.go serves read-only Git ref, paged commit, strict commit lookup (rejecting ambiguous abbreviations), and tree inspection including tracked `.decapod/*` paths.
internal/manifold/tracked_context.go compares tracked `.decapod/` governance and specification blobs between a selected commit and its selected parent, resolving inspected and changed paths against that revision's Git tree while excluding untracked local databases.
internal/manifold/workspace_inspect.go supports multi-parent merge diffs (`ReadWorkspaceDiffPageWithParent`, `comparison: "selected_parent"`).

## Local workspace disclosure

The local renderer supplies an optional dialog callback. The shared controller exposes contextual controls when that callback is present. The dialog uses a built-in example and maintains its own navigation and focus. It can open without reading repository records or making an external request. The local HTTP adapter supplies the optional outbound destination, and the renderer keeps the sample available when the adapter omits it.

## Topology
```text
Browser workspace
   |
Loopback HTTP server
   |-- embedded HTML, scripts and styles
   |-- local repository reader
   |-- SQLite evidence adapter
   |-- snapshot and fixture inputs
   +-- explicitly configured integrations
```

## Execution Path
Parse the selected source before presenting its observations.
Bind a loopback endpoint for local access by default.
Serve the application shell and request data for the current view.
Resolve source and evidence against the active selection.
Display unavailable records separately from verified outcomes.

## Concurrency and Runtime Model
Browser navigation may supersede outstanding reads.
A result for an earlier repository must not replace the current view.
Treat local actions separately from concurrent read requests.

## Deployment Topology
The Go executable includes the browser assets.
Local use does not require a hosted workspace.
Packaging with additional runtimes requires independent provenance checks.

## Data and Contracts
Fixtures must remain distinguishable from a real checkout.
Read-only mode prevents dispatching local actions.
Remote credentials must remain outside exported snapshots.
The local database and operational journal remain outside release inputs.

## Delivery Plan
Check the client manifest against the reviewed inputs.
Verify source parsing, UI behavior and configured Go proofs.
Inspect the initial commit for ancestry and unexpected refs.

## Risks and Mitigations
Scope stale responses to the selected revision.
Retain third-party notices when distributing bundled components.
Reject sensitive annotations and private runtime state during export.

## Overview evidence
The overview builder in internal/manifold/engine.go receives the selected tree identity from the export or interactive path. It counts recorded dependency edges separately from references to specifications. Input limits in components.go and output truncation in the overview builder make coverage partial. Network layout is optional and cannot displace required evidence. Tests in export_test.go compare the selected tree and commit, bound serialized size, and check the difference between incomplete data and an empty result.

## Historical investigation

In the shared workspace, `contributionActivity` in `workspace_substrate.js` formats the same contribution for Mesh, Source and Custody. A missing or unsafe operand makes only its own component total unknown throughout the loaded window. Manifold reads revision statistics independently and scores line churn only for complete pairs.

The Spacetime timeline exposes each historical endpoint in the button tooltip and repeats it in the selected banner. The shared reader validates the endpoint against the epoch detail and mesh. A source-free edge set requires explicit completeness and matching tree evidence. Missing statistics stay unknown even when some epochs are visible.

History uses the same file-to-component classifier as the selected tree. A streaming first-parent scan reads zero-terminated names, counting a change once per component. A rename can affect two components. The newest twelve entries form the preview, independently of the total or whether any original file remains today.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Core modules (0): none detected
- Plugin/extension modules (0): none detected
- Build manifests (2): `go.mod`, `tests/engineering/package.json`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `9e970bfb489471e49e42d71f5f1a05508ca59299796278db3294750170604802`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (3 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (265 files), `tests/` (2 files), `web/` (62 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->

## Active pane interaction

The shell delegates target cycling to the active mesh controller. It ranks projected centers of rendered stars or component geometry by distance from the center, without a depth occlusion test. Preview remains separate from committed selection. Activation rechecks scope and reuses the existing repository or record handler. WorkspaceDictation owns one native speech request and rejects callbacks from cancelled generations. The shell pairs voice playback with a single recorded Amnion exchange.
