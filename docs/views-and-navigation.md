# Views & 3D Navigation

Darkmatter pairs spatial 3D exploration with exact matrix, timeline, patch, and custody views so you can move from high-level architecture down to a single commit and its proof status.

---

## Flying Through the 3D Mesh

| Action | Control |
|---|---|
| Pan camera (up, left, down, right) | `W`, `A`, `S`, `D` (or `Shift + Drag`) |
| Orbit camera | `Q` / `E`, `Drag`, or two-finger horizontal scroll |
| Zoom in / out | `↑` / `↓`, `+` / `-`, or two-finger vertical scroll (`Shift + Scroll` for fine zoom) |
| Faster / precision movement | Hold `Shift` (fast) or `Z` (precision) |
| Reset 3D camera framing | `R` |
| Return to starting camera position | `Shift + R` |
| Jump to curated 3D camera angles | `Shift + 1`–`5` |
| Browse targets from center outward | `[` / `]` |
| Select target / dismiss overlay | `Enter` / `Esc` |
| Quick-jump to any module or workspace | `/` |
| Switch active view | `1`–`6` |
| Toggle View Layers & Filters | `Shift + V` |
| Cycle label presence (`Full` / `Compact` / `Hover` / `Off`) | `L` |
| Toggle architecture outline | `O` |
| Isolate orgs / repos (constellation) | `F` |
| Inspect selected module in 3D | `⌥ + Arrows` |
| Show view guide & legend | `I` |
| Toggle dark / light theme | `T` |
| Keyboard shortcuts & build ID | `?` |
| Leave full-screen (Mac app) | `Control + Command + F` |

Adjust flight speed and reading speed for your session in **Settings**.

---

## Matrix (`2`) and Spacetime (`3`)

- **Matrix (`2`):** Reveals reciprocal dependencies immediately—two highlighted cells on opposite sides of the diagonal indicate a circular import between two modules within a strongly connected component.
- **Spacetime (`3`):** Steps backward and forward through commits so you can see the exact revision where a dependency or cycle first appeared.

![Matrix highlighting reciprocal imports between graph and metrics](images/matrix.png)

![Spacetime displaying successive revisions of the Observatory Core dependency graph](images/spacetime.png)

---

## Source, Custody & Honest Scan Limits

- **Source:** Inspect the exact import, file tree, and patch that introduced a change at the selected revision.
- **Custody:** See which Decapod task, agent, and verification checks apply to that commit. A passing check on a later commit never retroactively marks an earlier unverified commit as verified, and external CI or runtime observations never establish Decapod proof on their own.
- **Incomplete-scan disclosure:** Darkmatter explicitly tells you when an analysis hit a file or byte limit. If a scan was partial, a missing edge alone is never presented as proof that two modules are independent.
