# Intent

## Product Outcome
Darkmatter gives engineers a way to inspect local files, changes, dependencies and evidence in the context of one selected revision. A solo developer can use it without signing in. A demo must make its synthetic origin clear.

## Scope
The Go client serves an embedded browser workspace. It can inspect an existing directory or read a snapshot. Local viewing does not enroll the checkout or share its database.

## Constraints
Keep credentials, private notebooks, task histories and machine data outside the client distribution. License the client under MIT and retain third-party notices. Never interpret a missing result as successful verification.

## Acceptance Criteria
The fixture labels synthetic evidence. A read-only view cannot trigger local action execution. Navigation preserves revision context. A fresh checkout has no credentials or inherited workspace state. Rebuilding the initial tree must not require historical source refs.

## First exploration
The README uses a synthetic architecture and a fixture-based command to teach the difference between local evidence and example data. A new user can inspect a checkout or a saved snapshot without uploading data. When a repository exceeds the relationship extraction budget, the overview must disclose missing coverage even if zero dependency edges remain.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Tracked significant codebase files: 327 across `.github/` (1), `README.md/` (1), `cmd/` (2), `desktop/` (1), `go.mod/` (1), `go.sum/` (1), `internal/` (259), `tests/` (2), `web/` (59)
- Core modules: 0 | Workflows: 1 | Integration targets: 0
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `420a315249d20e4bd03cd83e5194bac9803b8a6c307053d6a4d883c9e76f1caa`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (2 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (259 files), `tests/` (2 files), `web/` (59 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->
