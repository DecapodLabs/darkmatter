# Amnion & Terminal Workspace (TUI)

Investigate your codebase conversationally with **Amnion** or stay entirely in your terminal with `darkmatter tui`.

---

## Asking Amnion (`⌘A`)

Press `⌘A` while focused on the canvas to open Amnion:

- **Dictate & review:** Choose **Dictate**, review the transcribed question before sending, and press **Run**.
- **Listen back:** Choose **Play both** to hear your question followed by Amnion's answer summary. Press **Stop** at any time to interrupt playback.
- **Privacy boundary:**
  - The native **Mac app** requires **on-device speech recognition** and a local voice for playback.
  - In a **browser**, speech recognition may route through the browser's speech service and asks for your permission first.

---

## Terminal Workspace (`darkmatter tui`)

Open a fast, read-only terminal workspace for any repository:

```bash
darkmatter tui --repo .
```

Or try the built-in sample dataset:

```bash
darkmatter tui --fixture
```

On wide terminals, the TUI displays a record list and evidence inspector side by side; on narrow windows, the inspector opens cleanly over the list.

### TUI Keyboard Controls

| Action | Keys |
|---|---|
| Switch tabs (`Overview`, `Capsules`, `Agents`, `Blockers`, `Specs`, `Proofs`) | `←` `→` or `1`–`6` |
| Move selection | `↑` `↓` |
| Filter current list | `/` then type |
| Inspect evidence / return to list | `Enter` / `Esc` |
| Refresh or quit | `r` / `q` |
