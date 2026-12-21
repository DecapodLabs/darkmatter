# CLI Reference & Troubleshooting

## CLI Commands & Flags

| Command | Description |
|---|---|
| `darkmatter` | Launch the native Mac app (scans `~/src` by default). |
| `darkmatter --repo <path>` | Open Darkmatter scoped to a specific local repository checkout. |
| `darkmatter --repo <path> --read-only` | Inspect a repository without enabling local agent actions. |
| `darkmatter --fixture` | Launch Darkmatter with the synthetic Observatory Core sample project. |
| `darkmatter tui --repo <path>` | Open the read-only terminal workspace for a local repository. |
| `darkmatter tui --fixture` | Open the read-only terminal workspace with sample data. |
| `darkmatter --version` | Print the installed Darkmatter version. |
| `darkmatter components --json` | Print JSON availability and verification status for bundled `Pincher`, `Amnion`, and `Decapod`. |

---

## Troubleshooting

### Missing or unverified bundled components
Run `darkmatter components --json` and confirm `Pincher`, `Amnion`, and `Decapod` each report `available` and `verified`. If an upgrade was interrupted, reinstall or upgrade via Homebrew:
```bash
brew upgrade decapodlabs/tap/darkmatter
```

### Wrong project directory scanned on launch
Click the top-right gear icon (or press `⌘,`), choose **Choose project folder…**, and select your preferred source directory—or launch explicitly with `darkmatter --repo /path/to/repo`.

### Reporting a Bug
Open an issue at [DecapodLabs/darkmatter/issues](https://github.com/DecapodLabs/darkmatter/issues/new) with:
- Your `darkmatter --version` output
- Active view (`Mesh`, `Matrix`, `Spacetime`, `Source`, `Custody`, or `TUI`)
- Window/viewport size
- A minimal reproduction (using `--fixture` when possible)
