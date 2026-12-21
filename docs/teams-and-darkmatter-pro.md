# Local vs. Darkmatter Pro Teams

Darkmatter works for solo engineers completely free and offline—and scales cleanly to teams when multiple people and agents share a repository.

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

### Seat Roles

| Role | Capabilities |
|---|---|
| **Observer / Operator** | Read-only access to the shared repository's topology, decisions, custody, and proof history. |
| **Contributor** | Full read access plus authority to record tasks, decisions, and verification evidence on the shared repository. |

Local Git and Decapod work remains free with no account required. Paid seats apply only to shared team repositories.
