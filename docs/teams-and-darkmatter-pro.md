# Local vs. Darkmatter Pro Teams

Darkmatter works for solo engineers completely free and offline, and scales cleanly to teams when multiple people and agents share a repository.

---

## Published Pricing

| Plan / Role | Monthly | Annual (Save 8%) | Scope |
|---|---|---|---|
| **Free Local Mode** | **$0** | **$0** | Unlimited personal local repositories, offline Git & SQLite inspection, CLI, and TUI. No account required. |
| **Agents** | **$0** | **$0** | Unlimited Decapod-powered agents on your repositories. Model and provider spend stays completely separate. |
| **Darkmatter Pro · Contributor** | **$50 / month** | **$552 / year** | Per person, per shared repository. Full read access plus authority to record tasks, decisions, and verification evidence on the shared repository. |
| **Darkmatter Pro · Observer / Operator** | **$20 / month** | **$220.80 / year** | Per person, per shared repository. Read-only access to the shared repository's topology, decisions, custody, and proof history. |

*Estimate before applicable tax. Final confirmed price, tax, and renewal terms are shown before Stripe Checkout. Multi-repository volume estimates are available in the [Darkmatter Pro Pricing Estimator](https://decapodlabs.ai/pricing/), and enterprise procurement documentation is published at [Security & Procurement](https://decapodlabs.ai/trust/#procurement).*

---

## Free Local Mode

When you run Darkmatter against a local checkout:
- Git provides your commits, diffs, and dependency graph.
- Decapod stores your local task custody, decisions, and verification records inside `.decapod/data/decapod.db` on your machine.
- Pushing a Git branch keeps your local SQLite database, credentials, and work records strictly out of version control.

---

## Shared Team Repositories with Darkmatter Pro

When an agent traces a dependency cycle, records why it exists, and verifies a fix on your laptop, pushing the commit doesn't automatically share your local Decapod investigation database with teammates.

**Darkmatter Pro** gives your team and its Decapod-powered agents one shared knowledge and custody plane per repository so the next engineer—or the next agent—immediately sees:
- What decisions were made and why.
- Which exact revision passed verification.
- What blockers or follow-up tasks remain open.

### Purchase-First Checkout & In-App Activation

You can purchase Darkmatter Pro before pre-configuring a repository:

1. **Plan seats in Desktop or Web:** Open **Settings -> Darkmatter Pro & Billing** in the Darkmatter desktop app (no repository slug required before checkout) or start directly at [decapodlabs.ai/darkmatter/](https://decapodlabs.ai/darkmatter/?intent=onboard&purchase_contract=darkmatter_pro&source=desktop).
2. **Review live estimate & checkout via Stripe:** Pick Contributor and Observer / Operator seats and monthly or annual billing, review the transparent estimate, and complete Stripe Checkout on `decapodlabs.ai`.
3. **Connect & activate in-app:** Sign in with GitHub inside Darkmatter Desktop and click **Enable Darkmatter Pro for this repo** once your repository entitlement is verified. Darkmatter activates shared custody without requiring a separate terminal login.

Local Git and Decapod work remains free (`$0`) with no account required. Paid seats apply only to shared team repositories.

- **Multi-repository estimator:** [https://decapodlabs.ai/pricing/](https://decapodlabs.ai/pricing/)
- **Enterprise security & procurement:** [https://decapodlabs.ai/trust/#procurement](https://decapodlabs.ai/trust/#procurement)
