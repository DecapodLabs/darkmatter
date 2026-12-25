#!/usr/bin/env python3
"""Unit tests for scripts/cascade-upgrade-deps.py and Phase 2 cascade workflows.

Run via:
  python3 -m unittest scripts/test_cascade_upgrade_deps.py -v
  python3 -m unittest discover -s scripts -p 'test_*.py' -v
"""
from __future__ import annotations

import http.server
import importlib.util
import json
import os
import re
import shutil
import stat
import subprocess
import sys
import tempfile
import threading
import unittest
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

REPO_ROOT = Path(__file__).resolve().parent.parent
SCRIPT_PATH = REPO_ROOT / "scripts" / "cascade-upgrade-deps.py"
BUILD_SCRIPT_SRC = REPO_ROOT / "scripts" / "build-release.sh"
FRESHNESS_SCRIPT_SRC = REPO_ROOT / "scripts" / "check-runtime-freshness.sh"
CASCADE_UPGRADE_WORKFLOW = REPO_ROOT / ".github" / "workflows" / "cascade-upgrade.yml"
EMIT_CASCADE_WORKFLOW = REPO_ROOT / ".github" / "workflows" / "emit-release-cascade.yml"


def _load_module():
    spec = importlib.util.spec_from_file_location("cascade_upgrade_deps", SCRIPT_PATH)
    assert spec is not None and spec.loader is not None
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


cascade = _load_module()


def _make_assets(patterns: List[str], version: str) -> List[Dict[str, str]]:
    return [{"name": p.replace("{version}", version)} for p in patterns]


def _make_fixture(
    *,
    decapod_ver: str = "0.203.0",
    decapod_sha: str = "1111111111111111111111111111111111111111",
    pincher_ver: str = "0.6.0",
    pincher_sha: str = "2222222222222222222222222222222222222222",
    pincher_embedded_decapod: str = "0.203.0",
    amnion_ver: str = "0.5.0",
    amnion_sha: str = "3333333333333333333333333333333333333333",
    memoria_ver: str = "0.3.0",
    memoria_sha: str = "4444444444444444444444444444444444444444",
    pincher_cargo_style: str = "inline",
    omit_asset_pkg: Optional[str] = None,
    crate_overrides: Optional[Dict[str, Optional[str]]] = None,
) -> Dict[str, Any]:
    if pincher_cargo_style == "inline":
        cargo_toml = (
            '[package]\nname = "pincher"\nversion = "{pv}"\n\n'
            "[dependencies]\n"
            'decapod_kernel = {{ package = "decapod", version = "={dv}", default-features = false }}\n'
        ).format(pv=pincher_ver, dv=pincher_embedded_decapod)
    elif pincher_cargo_style == "string":
        cargo_toml = f'[dependencies]\ndecapod_kernel = "={pincher_embedded_decapod}"\n'
    elif pincher_cargo_style == "table":
        cargo_toml = (
            "[dependencies.decapod_kernel]\n"
            'package = "decapod"\n'
            f'version = "={pincher_embedded_decapod}"\n'
        )
    else:
        raise ValueError(f"Unknown cargo style: {pincher_cargo_style}")

    versions = {
        "decapod": (decapod_ver, decapod_sha),
        "pincher": (pincher_ver, pincher_sha),
        "amnion": (amnion_ver, amnion_sha),
        "memoria": (memoria_ver, memoria_sha),
    }

    releases: Dict[str, List[Dict[str, Any]]] = {}
    tag_commits: Dict[str, str] = {}
    crates: Dict[str, Optional[str]] = {}

    for pkg, spec in cascade.UPSTREAM_PACKAGES.items():
        repo = spec["repo"]
        ver, sha = versions[pkg]
        assets = _make_assets(spec["required_assets"], ver)
        if omit_asset_pkg == pkg:
            assets = assets[:-1]
        releases[repo] = [
            {
                "tag_name": f"v{ver}-rc.1",
                "draft": False,
                "prerelease": True,
                "published_at": "2026-12-24T00:00:00Z",
                "assets": assets,
            },
            {
                "tag_name": f"v{ver}",
                "draft": False,
                "prerelease": False,
                "published_at": "2026-12-25T00:00:00Z",
                "assets": assets,
            },
        ]
        tag_commits[f"{repo}@v{ver}"] = sha
        for crate_name in spec["crates"]:
            crates[crate_name] = ver

    if crate_overrides:
        crates.update(crate_overrides)

    return {
        "releases": releases,
        "tag_commits": tag_commits,
        "crates": crates,
        "files": {
            f"DecapodLabs/pincher@v{pincher_ver}:Cargo.toml": cargo_toml,
        },
    }


def _copy_build_script(tmp_dir: Path) -> Path:
    dst = tmp_dir / "build-release.sh"
    shutil.copy2(BUILD_SCRIPT_SRC, dst)
    return dst


def _run_cli(args: List[str]) -> Tuple[int, Dict[str, Any], str]:
    proc = subprocess.run(
        [sys.executable, str(SCRIPT_PATH)] + args,
        capture_output=True,
        text=True,
        check=False,
    )
    payload = json.loads(proc.stdout) if proc.stdout.strip().startswith("{") else {}
    return proc.returncode, payload, proc.stderr


class TestCascadeUpgradeDeps(unittest.TestCase):
    def test_converged_idempotent_noop_makes_zero_edits(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            tmp_dir = Path(tmp)
            build_script = _copy_build_script(tmp_dir)
            # First establish an aligned build-release.sh whose pins already satisfy diamond.
            aligned_pins = {
                "PINCHER_VERSION": "0.6.0",
                "PINCHER_COMMIT": "2222222222222222222222222222222222222222",
                "PINCHER_EMBEDDED_DECAPOD_VERSION": "0.203.0",
                "AMNION_VERSION": "0.5.0",
                "AMNION_COMMIT": "3333333333333333333333333333333333333333",
                "DECAPOD_VERSION": "0.203.0",
                "DECAPOD_COMMIT": "1111111111111111111111111111111111111111",
                "MEMORIA_VERSION": "0.3.0",
            }
            cascade.apply_build_release_pins(build_script, "5.2.1", aligned_pins)
            before_bytes = build_script.read_bytes()

            fixture_path = tmp_dir / "fixture.json"
            fixture_path.write_text(json.dumps(_make_fixture()), encoding="utf-8")

            rc, payload, stderr = _run_cli(
                [
                    "--apply",
                    "--json",
                    "--fixtures-json",
                    str(fixture_path),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc, 0, msg=stderr)
            self.assertEqual(payload["status"], "converged")
            self.assertFalse(payload["applied"])
            self.assertEqual(payload["previous_version"], "5.2.1")
            self.assertEqual(payload["next_version"], "5.2.1")
            self.assertEqual(payload["changes"], {})
            self.assertTrue(payload["diamond_invariant"]["satisfied"])
            self.assertEqual(build_script.read_bytes(), before_bytes)

    def test_diamond_barrier_rejects_skew_with_exit_2_and_zero_edits(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            tmp_dir = Path(tmp)
            build_script = _copy_build_script(tmp_dir)
            before_bytes = build_script.read_bytes()

            fixture = _make_fixture(
                decapod_ver="0.203.0",
                pincher_ver="0.5.0",
                pincher_sha="f3ca0e3479a1492189364f5e26f2d8d30a8e23b0",
                pincher_embedded_decapod="0.185.0",
                amnion_ver="0.5.0",
                memoria_ver="0.3.0",
            )
            fixture_path = tmp_dir / "skew.json"
            fixture_path.write_text(json.dumps(fixture), encoding="utf-8")

            rc, payload, stderr = _run_cli(
                [
                    "--apply",
                    "--json",
                    "--fixtures-json",
                    str(fixture_path),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc, 2, msg=stderr)
            self.assertEqual(payload["status"], "waiting_on_diamond")
            self.assertFalse(payload["applied"])
            self.assertFalse(payload["diamond_invariant"]["satisfied"])
            self.assertEqual(payload["diamond_invariant"]["pincher_embedded_decapod"], "0.185.0")
            self.assertEqual(payload["diamond_invariant"]["latest_decapod"], "0.203.0")
            self.assertEqual(build_script.read_bytes(), before_bytes)

            # Explicit manual override (--allow-embedded-decapod-skew) admits dry-run evaluation.
            rc_ov, pay_ov, stderr_ov = _run_cli(
                [
                    "--dry-run",
                    "--allow-embedded-decapod-skew",
                    "--json",
                    "--fixtures-json",
                    str(fixture_path),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc_ov, 0, msg=stderr_ov)
            self.assertEqual(pay_ov["status"], "dry_run_update")
            self.assertTrue(pay_ov["diamond_invariant"]["allow_skew"])
            self.assertFalse(pay_ov["diamond_invariant"]["satisfied"])
            self.assertEqual(build_script.read_bytes(), before_bytes)

    def test_repo_default_build_script_omits_host_workstation_path(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            fixture_path = Path(tmp) / "skew.json"
            fixture_path.write_text(
                json.dumps(_make_fixture(pincher_ver="0.5.0", pincher_embedded_decapod="0.185.0")),
                encoding="utf-8",
            )
            rc, payload, _ = _run_cli(["--dry-run", "--json", "--fixtures-json", str(fixture_path)])
            self.assertEqual(rc, 2)
            self.assertEqual(payload["build_script"], "scripts/build-release.sh")

    def test_diamond_satisfied_updates_all_pins_and_passes_runtime_freshness(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            tmp_dir = Path(tmp)
            build_script = _copy_build_script(tmp_dir)
            orig_version, _ = cascade.read_build_release_pins(build_script)
            expected_next_version = cascade.bump_patch(orig_version)
            before_bytes = build_script.read_bytes()

            fixture = _make_fixture(
                decapod_ver="0.203.0",
                decapod_sha="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
                pincher_ver="0.6.0",
                pincher_sha="bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
                pincher_embedded_decapod="0.203.0",
                amnion_ver="0.5.0",
                amnion_sha="cccccccccccccccccccccccccccccccccccccccc",
                memoria_ver="0.3.0",
                memoria_sha="dddddddddddddddddddddddddddddddddddddddd",
            )
            fixture_path = tmp_dir / "ready.json"
            fixture_path.write_text(json.dumps(fixture), encoding="utf-8")

            # 1. Dry-run first: exit 0, reports dry_run_update, leaves file untouched.
            rc_dry, dry_payload, stderr_dry = _run_cli(
                [
                    "--dry-run",
                    "--json",
                    "--fixtures-json",
                    str(fixture_path),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc_dry, 0, msg=stderr_dry)
            self.assertEqual(dry_payload["status"], "dry_run_update")
            self.assertFalse(dry_payload["applied"])
            self.assertEqual(dry_payload["next_version"], expected_next_version)
            self.assertEqual(build_script.read_bytes(), before_bytes)

            # 2. Apply update: exit 0, deterministic update, preserves executable bit.
            rc_apply, payload, stderr_apply = _run_cli(
                [
                    "--apply",
                    "--json",
                    "--fixtures-json",
                    str(fixture_path),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc_apply, 0, msg=stderr_apply)
            self.assertEqual(payload["status"], "updated")
            self.assertTrue(payload["applied"])
            self.assertEqual(payload["previous_version"], orig_version)
            self.assertEqual(payload["next_version"], expected_next_version)
            self.assertTrue(payload["diamond_invariant"]["satisfied"])

            expected_pins = {
                "PINCHER_VERSION": "0.6.0",
                "PINCHER_COMMIT": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
                "PINCHER_EMBEDDED_DECAPOD_VERSION": "0.203.0",
                "AMNION_VERSION": "0.5.0",
                "AMNION_COMMIT": "cccccccccccccccccccccccccccccccccccccccc",
                "DECAPOD_VERSION": "0.203.0",
                "DECAPOD_COMMIT": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
                "MEMORIA_VERSION": "0.3.0",
            }
            self.assertEqual(payload["next_pins"], expected_pins)

            parsed_ver, parsed_pins = cascade.read_build_release_pins(build_script)
            self.assertEqual(parsed_ver, expected_next_version)
            self.assertEqual(parsed_pins, expected_pins)
            self.assertTrue(bool(build_script.stat().st_mode & stat.S_IXUSR))

            # 3. Verify updated pins directly with scripts/check-runtime-freshness.sh
            #    against a local mock GitHub Releases API server (--check-upstream-latest).
            latest_map = {
                "/repos/DecapodLabs/decapod/releases/latest": "v0.203.0",
                "/repos/DecapodLabs/pincher/releases/latest": "v0.6.0",
                "/repos/DecapodLabs/amnion/releases/latest": "v0.5.0",
                "/repos/DecapodLabs/memoria/releases/latest": "v0.3.0",
            }

            class MockGitHubHandler(http.server.BaseHTTPRequestHandler):
                def do_GET(self) -> None:  # noqa: N802
                    tag = latest_map.get(self.path)
                    if not tag:
                        self.send_response(404)
                        self.end_headers()
                        return
                    body = json.dumps({"tag_name": tag}).encode("utf-8")
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(body)))
                    self.end_headers()
                    self.wfile.write(body)

                def log_message(self, format: str, *args: Any) -> None:  # noqa: A002
                    return

            server = http.server.HTTPServer(("127.0.0.1", 0), MockGitHubHandler)
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            try:
                api_base = f"http://127.0.0.1:{server.server_port}"
                # Run check-runtime-freshness.sh using the exact pins updated in build-release.sh.
                freshness_proc = subprocess.run(
                    [
                        "bash",
                        str(FRESHNESS_SCRIPT_SRC),
                        "--pincher-version",
                        parsed_pins["PINCHER_VERSION"],
                        "--pincher-commit",
                        parsed_pins["PINCHER_COMMIT"],
                        "--pincher-embedded-decapod-version",
                        parsed_pins["PINCHER_EMBEDDED_DECAPOD_VERSION"],
                        "--amnion-version",
                        parsed_pins["AMNION_VERSION"],
                        "--amnion-commit",
                        parsed_pins["AMNION_COMMIT"],
                        "--decapod-version",
                        parsed_pins["DECAPOD_VERSION"],
                        "--decapod-commit",
                        parsed_pins["DECAPOD_COMMIT"],
                        "--memoria-version",
                        parsed_pins["MEMORIA_VERSION"],
                        "--check-upstream-latest",
                        "--upstream-api-base",
                        api_base,
                    ],
                    capture_output=True,
                    text=True,
                    check=False,
                )
            finally:
                server.shutdown()
                server.server_close()

            self.assertEqual(
                freshness_proc.returncode,
                0,
                msg=f"freshness check failed:\nstdout={freshness_proc.stdout}\nstderr={freshness_proc.stderr}",
            )
            fresh_doc = json.loads(freshness_proc.stdout)
            self.assertEqual(fresh_doc["status"], "ok")
            self.assertFalse(fresh_doc["blocked"])
            self.assertTrue(fresh_doc["upstream_latest_checked"])
            self.assertTrue(fresh_doc["components"]["pincher"]["embedded_decapod_matches_decapod"])

            # 4. Second --apply run must converge cleanly with zero edits.
            after_first_apply = build_script.read_bytes()
            rc_second, payload_second, stderr_second = _run_cli(
                [
                    "--apply",
                    "--json",
                    "--fixtures-json",
                    str(fixture_path),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc_second, 0, msg=stderr_second)
            self.assertEqual(payload_second["status"], "converged")
            self.assertFalse(payload_second["applied"])
            self.assertEqual(build_script.read_bytes(), after_first_apply)

    def test_explicit_target_version_and_bounded_spec_update(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            tmp_dir = Path(tmp)
            build_script = _copy_build_script(tmp_dir)
            specs_file = tmp_dir / "INTERFACES.md"
            specs_file.write_text(
                "# Interfaces\n\nBefore block.\n\n"
                f"{cascade.SPEC_PINS_START}\nold pin block\n{cascade.SPEC_PINS_END}\n\n"
                "After block.\n",
                encoding="utf-8",
            )
            fixture_path = tmp_dir / "ready.json"
            fixture_path.write_text(json.dumps(_make_fixture()), encoding="utf-8")

            rc, payload, stderr = _run_cli(
                [
                    "--apply",
                    "--json",
                    "--target-version",
                    "5.4.0",
                    "--update-specs",
                    "--specs-file",
                    str(specs_file),
                    "--fixtures-json",
                    str(fixture_path),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc, 0, msg=stderr)
            self.assertEqual(payload["status"], "updated")
            self.assertEqual(payload["next_version"], "5.4.0")
            self.assertTrue(payload["specs_updated"])
            spec_text = specs_file.read_text(encoding="utf-8")
            self.assertIn("Before block.", spec_text)
            self.assertIn("After block.", spec_text)
            self.assertIn("`5.4.0`", spec_text)
            self.assertIn("`0.203.0`", spec_text)
            self.assertNotIn("old pin block", spec_text)

    def test_downgrade_refusal_blocks_lower_upstream_and_target_version(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            tmp_dir = Path(tmp)
            build_script = _copy_build_script(tmp_dir)
            before_bytes = build_script.read_bytes()

            # Case A: upstream decapod older than current default pin (0.200.0 < 0.201.2).
            downgrade_fixture = _make_fixture(
                decapod_ver="0.200.0",
                pincher_ver="0.6.0",
                pincher_embedded_decapod="0.200.0",
                amnion_ver="0.5.0",
                memoria_ver="0.3.0",
            )
            f1 = tmp_dir / "downgrade_pin.json"
            f1.write_text(json.dumps(downgrade_fixture), encoding="utf-8")

            rc1, payload1, _ = _run_cli(
                [
                    "--apply",
                    "--json",
                    "--fixtures-json",
                    str(f1),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc1, 4)
            self.assertEqual(payload1["status"], "downgrade_refused")
            self.assertFalse(payload1["applied"])
            self.assertEqual(build_script.read_bytes(), before_bytes)

            # Case B: explicit --target-version older than current DARKMATTER_VERSION.
            ok_fixture = _make_fixture()
            f2 = tmp_dir / "downgrade_target.json"
            f2.write_text(json.dumps(ok_fixture), encoding="utf-8")

            rc2, payload2, _ = _run_cli(
                [
                    "--apply",
                    "--json",
                    "--target-version",
                    "5.1.9",
                    "--fixtures-json",
                    str(f2),
                    "--build-script",
                    str(build_script),
                ]
            )
            self.assertEqual(rc2, 4)
            self.assertEqual(payload2["status"], "downgrade_refused")
            self.assertFalse(payload2["applied"])
            self.assertEqual(build_script.read_bytes(), before_bytes)

    def test_incomplete_upstream_release_or_crate_waits_fail_closed(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            tmp_dir = Path(tmp)
            build_script = _copy_build_script(tmp_dir)
            before_bytes = build_script.read_bytes()

            # Missing required release asset on decapod.
            f_assets = tmp_dir / "missing_asset.json"
            f_assets.write_text(json.dumps(_make_fixture(omit_asset_pkg="decapod")), encoding="utf-8")
            rc_a, pay_a, _ = _run_cli(
                ["--apply", "--json", "--fixtures-json", str(f_assets), "--build-script", str(build_script)]
            )
            self.assertEqual(rc_a, 3)
            self.assertEqual(pay_a["status"], "waiting_on_upstream")
            self.assertEqual(build_script.read_bytes(), before_bytes)

            # crates.io lagging behind GitHub release for amnion-ai.
            f_crate = tmp_dir / "lagging_crate.json"
            f_crate.write_text(
                json.dumps(_make_fixture(crate_overrides={"amnion-ai": "0.4.1"})),
                encoding="utf-8",
            )
            rc_c, pay_c, _ = _run_cli(
                ["--apply", "--json", "--fixtures-json", str(f_crate), "--build-script", str(build_script)]
            )
            self.assertEqual(rc_c, 3)
            self.assertEqual(pay_c["status"], "waiting_on_upstream")
            self.assertEqual(build_script.read_bytes(), before_bytes)

    def test_cargo_dep_parser_supports_string_inline_and_table_forms(self) -> None:
        for style in ("inline", "string", "table"):
            fixture = _make_fixture(pincher_cargo_style=style, pincher_embedded_decapod="0.203.0")
            toml_text = fixture["files"]["DecapodLabs/pincher@v0.6.0:Cargo.toml"]
            self.assertEqual(
                cascade.parse_cargo_dep_version(toml_text, "decapod_kernel"),
                "0.203.0",
                msg=f"Failed parsing style={style}",
            )


class TestCascadeWorkflowInvariants(unittest.TestCase):
    def test_cascade_upgrade_workflow_invariants(self) -> None:
        self.assertTrue(CASCADE_UPGRADE_WORKFLOW.is_file(), "Missing cascade-upgrade.yml")
        text = CASCADE_UPGRADE_WORKFLOW.read_text(encoding="utf-8")

        required_snippets = [
            "repository_dispatch:",
            "types: [upstream-release-published]",
            "workflow_dispatch:",
            "dry_run:",
            "target_version:",
            "group: cascade-upgrade-deps",
            "cancel-in-progress: false",
            "github.repository == 'DecapodLabs/darkmatter'",
            "scripts/cascade-upgrade-deps.py",
            'if [ "$rc" -eq 2 ]',
            "waiting_on_diamond",
            "bash scripts/check-runtime-freshness.sh --check-upstream-latest",
            "go test",
            "node --test web/darkmatter-ui.test.mjs",
            "cascade/deps-upgrade",
            "CASCADE_APP_ID",
            "CASCADE_APP_PRIVATE_KEY",
            "GH_APP_ID",
            "GH_APP_PRIVATE_KEY",
            "github.token",
            "gh pr merge",
            "--auto --squash",
        ]
        for needle in required_snippets:
            self.assertIn(needle, text, msg=f"cascade-upgrade.yml missing required contract: {needle!r}")

        # Security invariant: never interpolate untrusted inputs or event payloads directly inside run: blocks.
        for line in text.splitlines():
            stripped = line.strip()
            if "${{ inputs." in stripped or "${{ github.event." in stripped:
                self.assertRegex(
                    stripped,
                    r"^[A-Z0-9_]+:\s*\$\{\{",
                    msg=f"Unsafe inline expression outside env mapping in cascade-upgrade.yml: {line!r}",
                )

    def test_emit_release_cascade_workflow_invariants(self) -> None:
        self.assertTrue(EMIT_CASCADE_WORKFLOW.is_file(), "Missing emit-release-cascade.yml")
        text = EMIT_CASCADE_WORKFLOW.read_text(encoding="utf-8")

        required_snippets = [
            "release:",
            "types: [published]",
            "workflow_dispatch:",
            "github.repository == 'DecapodLabs/darkmatter'",
            "DecapodLabs/homebrew-tap",
            "upstream-release-published",
            "CASCADE_APP_ID",
            "CASCADE_APP_PRIVATE_KEY",
            "GH_APP_ID",
            "GH_APP_PRIVATE_KEY",
            "skipped_unconfigured",
        ]
        for needle in required_snippets:
            self.assertIn(needle, text, msg=f"emit-release-cascade.yml missing required contract: {needle!r}")

        for line in text.splitlines():
            stripped = line.strip()
            if "${{ inputs." in stripped or "${{ github.event." in stripped:
                self.assertRegex(
                    stripped,
                    r"^[A-Z0-9_]+:\s*\$\{\{",
                    msg=f"Unsafe inline expression outside env mapping in emit-release-cascade.yml: {line!r}",
                )

    def test_public_repo_hygiene_zero_private_references(self) -> None:
        files_to_scan = [
            SCRIPT_PATH,
            Path(__file__).resolve(),
            CASCADE_UPGRADE_WORKFLOW,
            EMIT_CASCADE_WORKFLOW,
        ]
        # Reject local workstation paths or unapproved secret tokens across all new files.
        forbidden_patterns = [
            re.compile(r"/Users/[A-Za-z0-9._-]+/"),
            re.compile(r"ghp_[A-Za-z0-9]{20,}"),
            re.compile(r"-----BEGIN (?:RSA |EC )?PRIVATE KEY-----"),
        ]
        for path in files_to_scan:
            text = path.read_text(encoding="utf-8")
            for pat in forbidden_patterns:
                self.assertIsNone(
                    pat.search(text),
                    msg=f"Forbidden pattern {pat.pattern!r} matched in {path.name}",
                )


if __name__ == "__main__":
    unittest.main()
