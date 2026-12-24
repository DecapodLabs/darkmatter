# Amnion & Terminal Workspace (TUI)

Investigate your codebase conversationally with **Amnion** or stay entirely in your terminal with `darkmatter tui`.

---

## Asking Amnion

Amnion supports keyboard-first text prompts, voice dictation, and threaded agent streams directly from the workspace canvas:

| Action | Control |
|---|---|
| Quick Amnion prompt (minified; `⤢` expands; Thread 0 by default) | `C` |
| Open full Amnion chat interface | `⌘C` |
| Open Amnion from the canvas (in text fields, `⌘A` still selects all text) | `⌘A` or `⌘K` |
| Voice input (hold push-to-talk or tap latch; configurable in Settings) | `V` |
| Live Call (continuous voice + ONNX neural playback) | `⌘V` |
| Target threaded agent stream `#1`–`#9` (`⌘0` returns to Thread 0) | `⌘1`–`⌘9` / `⌘0` |
| Cycle threaded agent streams (`#1 → #2 → … → Thread 0`) | `⌘Space` |

- **Dictate & review:** Choose **Dictate**, review the transcribed question before sending, and press **Run**.
- **Listen back:** Choose **Play both** to hear your question followed by Amnion's answer summary, or **Read reply** for the answer alone. Press **Stop** at any time to interrupt playback.
- **Privacy boundary:**
  - The native **Mac app** requires **on-device speech recognition** and a local voice for playback.
  - In a **browser**, speech recognition may route through the browser's speech service and asks for your permission first.
- **Standalone Amnion CLI:** You can also launch the bundled Amnion terminal interface directly for a local repository:
  ```bash
  darkmatter amnion --repo .
  ```

---

## Terminal Workspace (`darkmatter tui`)

Open a fast, read-only terminal workspace for any repository:

```bash
darkmatter tui --repo .
```

Or try the built-in deterministic sample dataset:

```bash
darkmatter tui --fixture
```

You can also replay a saved JSON snapshot (`darkmatter tui --snapshot <file>`) or render a single deterministic frame to stdout (`darkmatter tui --fixture --once --view proofs --width 120 --height 40`).

On wide terminals, the TUI displays a record list and evidence inspector side by side; on narrow windows, the inspector opens cleanly over the list.

### TUI Keyboard Controls

| Action | Keys |
|---|---|
| Switch tabs (`Overview`, `Capsules`, `Agents`, `Blockers`, `Specs`, `Proofs`) | `←` `→` or `1`–`6` |
| Move selection | `↑` `↓` |
| Filter current list | `/` then type |
| Inspect evidence / return to list | `Enter` / `Esc` |
| Refresh or quit | `r` / `q` |
