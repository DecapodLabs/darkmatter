# Architecture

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

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Core modules (0): none detected
- Plugin/extension modules (0): none detected
- Build manifests (2): `go.mod`, `tests/engineering/package.json`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `420a315249d20e4bd03cd83e5194bac9803b8a6c307053d6a4d883c9e76f1caa`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (2 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (259 files), `tests/` (2 files), `web/` (59 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->
