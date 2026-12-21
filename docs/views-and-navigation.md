# Views & 3D Navigation

Darkmatter pairs spatial 3D exploration with exact matrix, timeline, patch, and custody views so you can move from high-level architecture down to a single commit and its proof status.

---

## Flying Through the 3D Mesh

| Action | Control |
|---|---|
| Pan camera | `W`, `A`, `S`, `D` |
| Orbit camera | `Q` / `E` (or two-finger horizontal scroll) |
| Zoom in / out | `↑` / `↓` (or two-finger vertical scroll) |
| Faster / precision movement | Hold `Shift` (fast) or `Z` (precision) |
| Frame whole view | `R` |
| Reset to starting camera | `Shift + R` |
| Highlight & cycle targets near center | `]` / `[` |
| Open highlighted repo or inspect component | `Enter` |
| Dismiss overlay or target | `Esc` |
| Ask Amnion (on canvas) | `⌘A` (in text fields, `⌘A` selects all text) |
| Keyboard guide & build ID | `?` |
| Leave full-screen (Mac app) | `Control + Command + F` |

Adjust flight speed and reading speed for your session in **Settings**.

---

## Matrix (`2`) and Spacetime (`3`)

- **Matrix (`2`):** Reveals reciprocal dependencies immediately—two red cells on opposite sides of the diagonal indicate a circular import between two modules.
- **Spacetime (`3`):** Steps backward and forward through commits so you can see the exact revision where a dependency or cycle first appeared.

![Matrix highlighting reciprocal imports between graph and metrics](images/matrix.png)

![Spacetime displaying successive revisions of the Observatory Core dependency graph](images/spacetime.png)

---

## Source, Custody & Honest Scan Limits

- **Source:** Inspect the exact import, file tree, and patch that introduced a change.
- **Custody:** See which Decapod task, agent, and verification checks apply to that commit. A passing check on a later commit never retroactively marks an earlier unverified commit as verified.
- **Incomplete-scan disclosure:** Darkmatter explicitly tells you when an analysis hit a file or byte limit. If a scan was partial, a missing edge alone is never presented as proof that two modules are independent.
