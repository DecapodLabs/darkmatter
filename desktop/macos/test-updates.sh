#!/bin/bash
# Exercise release selection without network, package installation or a window.
set -euo pipefail
cd "$(dirname "$0")"
{
  sed '/^let app = NSApplication.shared/,$d' DarkmatterApp.swift
  cat <<'SWIFT'
let old = "  version \"5.2.9\"\n  sha256 \"" + String(repeating: "a", count: 64) + "\"\n"
let next = "  version \"5.2.10\"\n  sha256 \"" + String(repeating: "b", count: 64) + "\"\n"
func eligible(_ formula: String) -> Bool {
    DesktopRelease.upgrade(from: old, to: formula, running: "5.2.9") != nil
}
precondition(eligible(next))
for invalid in [old, next + "extra code\n", next + next, next.replacingOccurrences(of: "5.2.10", with: "5.2.1"),
                next.replacingOccurrences(of: "5.2.10", with: "5.3.0-beta"), next.replacingOccurrences(of: "b", with: "a"),
                next.replacingOccurrences(of: "b", with: "z")] {
    precondition(!eligible(invalid))
}
let launch = ["--url", "http://127.0.0.1:3000", "--parent-pid", "123", "--workspace-resume"]
let options = ["--repo=demo path", "--read-only=true"]
precondition(DesktopRelease.arguments(launch + options, environment: [:]) == options)
precondition(DesktopRelease.arguments([], environment: [:]) == [])
precondition(DesktopRelease.arguments(Array(launch.prefix(4)), environment: [:]) == nil)
for option in ["--port=9000", "--air-gap", "--unknown=value", "--url=other"] {
    precondition(DesktopRelease.arguments(launch + [option], environment: [:]) == nil)
}
for env in [["DARKMATTER_AIR_GAP": "TrUe"], ["DARKMATTER_AIR_GAP": "1"], ["DARKMATTER_BIN": "custom"]] {
    precondition(DesktopRelease.arguments(launch, environment: env) == nil)
}
print("Release ordering, recipe integrity, launch scope and air gap passed")
SWIFT
} | swift -
