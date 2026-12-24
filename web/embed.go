package web

import "embed"

//go:embed index.html standalone.js standalone.css darkmatter-ui.js darkmatter-ui.css amnion-ui.js vendor/xterm/xterm.mjs vendor/xterm/addon-fit.mjs vendor/xterm/xterm.css morphogenesis/index.html morphogenesis/morphogenesis.js morphogenesis/topology_layout.js morphogenesis/spatial_query.js morphogenesis/reasoning_algebra.js morphogenesis/reasoning_program.js morphogenesis/design_space.js morphogenesis/split_comparator.js morphogenesis/webgl2_engine.js morphogenesis/superstructure_controller.js morphogenesis/preview_adapter.js morphogenesis/local_http_adapter.js morphogenesis/renderer.js morphogenesis/superstructure.css morphogenesis/style.css morphogenesis/workspace_substrate.js morphogenesis/workspace_mesh3d.js morphogenesis/workspace_planar.js morphogenesis/workspace_amnion.js morphogenesis/workstation_perf.js morphogenesis/workstation_shell.js morphogenesis/workstation_commands.js morphogenesis/terminal_surface.js morphogenesis/browser_surface.js morphogenesis/workspace_shell.js morphogenesis/workspace.css assets/obsidian-fluted-plate.jpg
var Assets embed.FS
