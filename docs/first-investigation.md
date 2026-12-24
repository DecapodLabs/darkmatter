# First Investigation: What Shipped, and How Can I Verify It?

This walkthrough takes you from the public demo to one concrete answer to **"What shipped, and how can I verify it?"**—following a visible change down to its repository, commit, and verification record, seeing how incomplete evidence appears, and then switching to a single local repository of your own.

All examples below use Darkmatter's built-in public fixtures (`Observatory Core (Preview)` and the deterministic `--fixture` dataset). No account or private repository is required.

---

## Step 1: Open the Demo

Choose either entry point:

- **In your browser:** Open [decapodlabs.ai/darkmatter/](https://decapodlabs.ai/darkmatter/) (no sign-in required). The signed-out browser preview opens an interactive public open-source preview (**`uber-go/ratelimit` `v0.3.1`**, plus switchable public open-source previews), alongside the embedded **Preview · Reference Architecture (Non-Customer)** dataset (**Observatory Core (Preview)** with `12` modules, `18` links, and one circular dependency, and **Telemetry Mesh (Preview)**) referenced in the step-by-step walkthrough below.
- **Locally with the Mac app or CLI:** Launch the built-in deterministic fixture:
  ```bash
  darkmatter --fixture
  ```
  Or inspect the same deterministic fixture in your terminal:
  ```bash
  darkmatter tui --fixture
  ```

Both modes watermark the session clearly (`Preview · Reference Architecture` in the browser preview; `OFFLINE FIXTURE` in `--fixture` mode) so demonstration data is never confused with live repository truth.

---

## Step 2: Follow One Visible Change to Its Repository and Commit

In **Observatory Core (Preview)**:

1. **Spot the anomaly in Mesh (`1`):** Look at the two highlighted modules in the `domain` layer: `domain/graph` and `domain/metrics`. Follow the directed edge from `domain/graph` to `domain/metrics`, then follow the return edge from `domain/metrics` back to `domain/graph`.
2. **Confirm the reciprocal dependency in Matrix (`2`):** Press `2` (or select **Matrix**). Two highlighted cells sit symmetrically across the diagonal for `domain/graph` and `domain/metrics`—confirming a circular import within a strongly connected component.
3. **Pinpoint the exact commit in Spacetime (`3`):** Press `3` (or select **Spacetime**) and step backward through the reference commits:
   - At revision `1000001` (`chore(preview): initialize reference kernel and storage boundaries`) and `2000002` (`feat(preview): add domain scheduler and verification contract`), no cycle exists between `domain/graph` and `domain/metrics`.
   - At revision `3000003` (`feat(preview): wire HTTP interface gateway and projection cache`), the reciprocal dependency between `domain/graph` and `domain/metrics` first appears and remains present through HEAD `5000005` (`feat(preview): verify reference architecture proofs across all layers`).
4. **Inspect the files in Source:** Click a module or commit to open **Source**, where you can inspect the exact files, imports, and patch context for the selected revision.
5. **Check the evidence in Custody:** Open **Custody** (or run `darkmatter tui --fixture` and switch to **Proofs** with `6`) to see which task, agent, and verification checks apply to that exact revision.

In the local deterministic fixture (`darkmatter --fixture` / `darkmatter tui --fixture`), you can inspect the same chain in **Custody** and the **TUI**:
- **Repository & branch:** `DecapodLabs/demo-cockpit` on `agent/agent-orion/code_01dm_reconc04-policy-envelope` (HEAD `8f4c2a1d3493`, baseline `refs/heads/main` at `842cb988339a`).
- **Completed, verified work:** Task `arch_01dm_topo01` (*Enforce multi-shard tenant-affine routing with fail-closed generation fences*) shows `status: done` and `verification_state: verified` backed by revision-bound proof records.

---

## Step 3: How Incomplete Evidence Appears

Darkmatter never hides missing proof or upgrades a claim into a verified outcome. When evidence is partial, stale, or absent, it surfaces explicitly:

| Condition | How Darkmatter Shows It |
|---|---|
| **Claimed without passing proof** | Tasks marked done without passing revision-bound verification appear as `claimed_unverified` (never `verified`). |
| **Stale or later-commit proof** | A passing check on a later commit never retroactively marks an earlier unverified commit as verified. |
| **Missing verification records** | When a repository or fixture omits verification tables (for example, the adapter fixture intentionally omits `task_verification`), Darkmatter reports `Status: missing` explicitly rather than showing a green check. |
| **Unobserved scorecard dimensions** | Dimensions without backing evidence render as `unobserved (0/0)` rather than fabricating a passing ratio. |
| **Incomplete scan limits** | If repository analysis hits a file or byte limit, Darkmatter discloses the partial scan; a missing dependency edge is never presented as proof that two modules are independent. |
| **Contradicted or missing causal telemetry** | Read-only causal backtraces abstain honestly as `CauseUnknown` when telemetry is missing or contradicted by exact-HEAD proof. |

---

## Step 4: How the Demo Differs from Opening One Local Repository

| Dimension | Public Demo (`decapodlabs.ai/darkmatter/` or `--fixture`) | One Local Repository (`darkmatter --repo .`) |
|---|---|---|
| **Data source** | Built-in non-customer reference architecture (`Preview`) or deterministic `OFFLINE FIXTURE`. | Your live local Git history and local `.decapod/data/decapod.db` (if Decapod is initialized). |
| **Account required** | None. | None. |
| **Repository mutations** | Zero (strictly read-only fixture). | Zero by default for inspection; pass `--read-only` to also disable local Amnion/Pincher actions. |
| **Amnion interaction** | Read-only reference queries against the preview dataset. | Full local Amnion bridge (`C` / `⌘C` / `V` / `⌘V` / `⌘A`) scoped to your checkout, unless `--read-only` is set. |
| **Switching to your own repo** | Click **Continue with GitHub** in the browser, or install locally and run `darkmatter --repo /path/to/repo`. | Already pointed at your checkout; use `--repos` or `--scan` to add additional local repositories. |

To run the same investigation on your own repository right now:

```bash
cd /path/to/your-repo
darkmatter --repo . --read-only
```

Or in your terminal:

```bash
darkmatter tui --repo .
```

---

## Underlying Governance Record & In-Progress Capabilities

### Where the Underlying Proof Comes From

Darkmatter visualizes Git structure alongside Decapod's commit-bound custody and verification records. To trace how an individual change's intent, governance plan, checkpoints, and validation proof are recorded in the repository itself, read the **[Decapod documentation](/docs/decapod/)** and its historical investigation walkthrough ([DecapodLabs/decapod#2619](https://github.com/DecapodLabs/decapod/issues/2619)).

### Shipped Controls vs. Tracked Upcoming Work

All controls documented in this walkthrough—**Mesh (`1`)**, **Matrix (`2`)**, **Spacetime (`3`)**, **Source**, **Custody**, **TUI (`darkmatter tui`)**, and **Amnion (`C`, `⌘C`, `V`, `⌘V`, `⌘A`, `⌘K`)**—are verified and available on `main` today.

Several deeper estate-scale investigation capabilities are actively in progress and tracked publicly rather than claimed as shipped:
- **High-volume fleet activity & coordination overhead qualification** ([DecapodLabs/darkmatter#81](https://github.com/DecapodLabs/darkmatter/issues/81)): distinguishing attributable productive execution from retries, reverts, merge commits, and missing telemetry across multi-thousand-commit days without inferring productivity from commit volume.
- **Ask Amnion "what shipped" cross-estate briefing** ([DecapodLabs/darkmatter#97](https://github.com/DecapodLabs/darkmatter/issues/97)): grouping results by intended outcome and exact revision (`proposed`, `pushed`, `verified`, `merged`, `deployed`, `reverted`, `unknown`), showing deployment only with deployment evidence, and separating human decisions from agent-recoverable failures.
- **Hosted demo first-time visitor orientation** ([DecapodLabs/decapodlabs.github.io#274](https://github.com/DecapodLabs/decapodlabs.github.io/issues/274)): contextual framing on the hosted demo surface to clarify the estate demonstration versus single-repository onboarding without reducing estate-scale fidelity.
