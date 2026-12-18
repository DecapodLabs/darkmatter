# Security

## Mac updates

Skip update checks for air-gap, remote, custom executable and unknown launch configurations. Require a clean official HTTPS tap on main, a fast forward limited to the formula and README, and an unchanged recipe apart from version and SHA-256. The package manager verifies the download. Check bundle structure, code signature integrity and CLI version before launch. An ad hoc signature does not establish Apple distribution identity. The updater passes no workspace options to Git or Homebrew. The guide renders release text as data. A web message can request native confirmation only for a pending native update.


## Threat Model

Opening an untrusted repository can expose source, paths and private work records. Treat repository text as data. The loopback server checks request origin through `internal/loopback`. Keep local action controls disabled during read-only inspection.

## Native project selection

Only a main-frame message from the exact loopback origin may request the Mac folder picker. The native panel supplies the folder after confirmation. Cancellation leaves the preference unchanged. The launcher keeps the previous value locally when replacing a selection and never returns either path to the web bridge. The preference affects discovery on a later launch without changing the running investigation.

## Authentication

Local viewing requires no service login. A shared locator identifies a view.

## Authorization

Receiving a locator grants no access to files, service data or agent actions. Recheck permissions before resolving an external source.

## Investigation boundaries

Use literal pathspecs for history and follow operations. On return from All Workspaces, re-read repository access and carry view locators only when identity, scope and the observed revision still agree. A prior decision card is never evidence for the new observation.

An inventory with a missing selected tree, an out-of-order path or an invalid cursor cannot extend scope for a source read. Static targets outside the preview must still occur in the eligible committed path set.

## Data Classification

Keep credentials, session files, local databases and private proofs outside Git. In temporary views the role menu, Amnion and programmatic link API must withhold links containing repository identity, revision or focus. Verify this behavior after switching repositories with a menu open.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Security/policy/auth surfaces (13): `internal/delivery/policy.go`, `internal/eval/comprehension_eval.go`, `internal/eval/comprehension_eval_test.go`, `internal/eval/comprehension_test.go`, `internal/eval/human_study_protocol.go`, `internal/eval/human_study_protocol_test.go`, `internal/eval/release_gate.go`, `internal/eval/release_gate_test.go`, `internal/eval/scale_budget.go`, `internal/eval/scale_budget_test.go`, `internal/lenses/security.go`, `internal/scene/comprehension_eval_test.go`, `internal/server/security_hardening_test.go`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `630f7d44d8068c57074e679224bb49793b30943029f47b3759bad7fc32536172`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (3 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (265 files), `tests/` (2 files), `web/` (61 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->

## Speech and account boundaries

The native account action accepts no destination from the page. Offer it only after local health explicitly reports air-gap enforcement off and no remote view. Local browser input never starts browser speech recognition. The main frame at the exact loopback origin may request dictation, subject to a native confirmation and system permissions. Require on-device recognition and stop recording within 45 seconds or when the app resigns active. Browser speech recognition may send audio to a browser service and requires an explicit warning and confirmation. Only local synthesis voices may speak workspace content. Dictation creates editable input and has no submission authority.
