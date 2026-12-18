# Darkmatter flight study

Try navigating a dependency graph entirely by keyboard, drafting a request about a different component, and switching models during a simulated response. This example uses the Observatory Core fixture. It has no agent connection, provider traffic, account access or repository writes. Profiles and drafts stay in memory until reload.

From this directory, use Node.js 22 or later and run

```sh
npm ci --ignore-scripts
npm run build
```

Open the generated `dist/Darkmatter-Flight.html` at the repository root in a desktop browser with WebGL 2. No server is required. The build adapts an in-memory copy of the renderer. If the camera integration points move, it stops so the adapter can be reviewed. The production renderer and its keyboard bindings remain unchanged.

- Pan with WASD. Hold Shift to move quickly or Z for precision. Orbit with Q/E and zoom with the up and down arrows.
- Press F to lock onto the module nearest the reticle. The study ranks projected module centers and does not test depth occlusion. Use left and right to follow callers and imports. Escape returns to the preceding view. R resets.
- Press B, choose a report, then K or ⌘A. Type an instruction, check the target and save a demo draft. Revisit it in Activity. The sample resolver matches a small vocabulary of names and report numbers.
- Press comma to configure simulated endpoints and agent preferences. Never enter credentials or private URLs.
- Press P, then Enter. Select another model while text is streaming and choose Switch now. The scripted run should keep its ID and completed steps. Partial text remains marked as cancelled. This exercise cannot prove provider cancellation or safe replay of external actions.

Voice is optional and off initially. Enabling it lets Space start browser speech recognition. Hold to talk or tap to latch. Tap again to finish. Use synthetic phrases only because the browser may send speech to its recognition service. Escape or switching windows cancels recording.

## Browser regression

With Python Playwright and Chromium installed, run `python3 smoke.py` from this directory after building. The test substitutes speech input and blocks HTTP traffic. It exercises only the example. Physical microphone behavior, native macOS shortcuts, actual provider handoff and production authorization need independent qualification.
