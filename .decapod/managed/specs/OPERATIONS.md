# Operations

## Build, packaging and runtime

On Apple silicon with macOS 14 or newer, install the release using `brew install decapodlabs/tap/darkmatter` and launch `darkmatter`. The default scan root is `~/src`. The formula installs the native app alongside the command-line executable. Check the client version and bundled runtime integrity with `darkmatter --version` and `darkmatter components --json`. For development, build `./cmd/darkmatter` with CGO disabled. Start `darkmatter --fixture --browser` to check loopback startup with synthetic data. For local review, use `--repo` and `--read-only`. Stop the process with Ctrl+C.

The release pipeline uses `scripts/build-release.sh` to embed pinned Pincher, Amnion and Decapod binaries. Packaging a native macOS distribution also requires the Swift launcher and Info.plist from `desktop/macos`, the client license and third-party notices. Verify the final archive digest, app signature and `darkmatter components --json` after extraction.

## Investigation boundaries

Returning to All Workspaces mounts one constellation, including from Source and split comparisons. Returning through repository search can restore the prior layout after a fresh read. The gallery label alone cannot establish a successful view transition.

## Service Level Objectives

Use the empirical ceilings in `internal/eval/scale_budget.go` for the synthetic SQLite workload. The production targets include a 100 ms snapshot p95 and 120 ms scene p95. Measure the full workload before making claims about performance.

## Monitoring

Check loopback health at `/api/v1/health` and inspect the snapshot watermark before diagnosing a stalled view. Compare the active checkout and revision against the source pane. Keep diagnostics local and redact repository paths and identifiers before sharing reports.

## Incident Response

When a comparison looks stale, check the selected repository, commit and tree before refreshing. Keep the original checkout and evidence intact. If a release fails verification, stop distribution and return to the last verified artifact. Preserve its manifest and checksum.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Operational/deployment/workflow surfaces (1): `.github/workflows/decapod-validate.yml`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `74ed16fb06abc3723e5a8cf010d6fc39decd2de88777d40fe3a9dde6cc32c56c`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (2 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (259 files), `tests/` (2 files), `web/` (60 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->
