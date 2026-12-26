#!/usr/bin/env python3
"""Unit and contract tests for automated release cuts, scheduled cascade, and release-only PR validation.

Run via:
  python3 -m unittest scripts/test_release_workflow.py -v
  python3 -m unittest discover -s scripts -p 'test_*.py' -v
"""
from __future__ import annotations

import importlib.util
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import textwrap
import unittest
from pathlib import Path
from typing import Any, Dict, List, Tuple

REPO_ROOT = Path(__file__).resolve().parent.parent
RELEASE_PLEASE_CONFIG = REPO_ROOT / "release-please-config.json"
RELEASE_PLEASE_MANIFEST = REPO_ROOT / ".release-please-manifest.json"
BUILD_SCRIPT = REPO_ROOT / "scripts" / "build-release.sh"
CASCADE_SCRIPT = REPO_ROOT / "scripts" / "cascade-upgrade-deps.py"
RELEASE_WORKFLOW = REPO_ROOT / ".github" / "workflows" / "release.yml"
CASCADE_WORKFLOW = REPO_ROOT / ".github" / "workflows" / "cascade-upgrade.yml"
VALIDATE_WORKFLOW = REPO_ROOT / ".github" / "workflows" / "decapod-validate.yml"
EMIT_WORKFLOW = REPO_ROOT / ".github" / "workflows" / "emit-release-cascade.yml"


def _load_cascade_module():
    spec = importlib.util.spec_from_file_location("cascade_upgrade_deps_rel", CASCADE_SCRIPT)
    assert spec is not None and spec.loader is not None
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


cascade = _load_cascade_module()


def _simulate_release_please_generic_update(content: str, next_version: str) -> str:
    """Replicate googleapis/release-please Generic inline updater (`x-release-please-version`)."""
    inline_re = re.compile(r"x-release-please-(?P<scope>major|minor|patch|version-date|version|date)")
    version_re = re.compile(r"(\d+)\.(\d+)\.(\d+)(-[\w.]+)?(\+[-\w.]+)?")
    out_lines: List[str] = []
    for line in content.splitlines():
        m = inline_re.search(line)
        if m and m.group("scope") == "version":
            out_lines.append(version_re.sub(next_version, line, count=1))
        else:
            out_lines.append(line)
    return "\n".join(out_lines) + ("\n" if content.endswith("\n") else "")


def _extract_validate_classifier_python() -> str:
    text = VALIDATE_WORKFLOW.read_text(encoding="utf-8")
    m = re.search(
        r"python3 - \"\$GITHUB_OUTPUT\" <<'PY'\n(?P<body>.*?)\n[ \t]*PY\b",
        text,
        re.S,
    )
    assert m is not None, "Could not locate embedded Python classifier in decapod-validate.yml"
    return textwrap.dedent(m.group("body"))


def _extract_run_blocks(workflow_text: str) -> List[Tuple[int, str]]:
    """Return `(start_line_no, run_script_text)` for every `run:` block in a GitHub workflow."""
    lines = workflow_text.splitlines()
    blocks: List[Tuple[int, str]] = []
    i = 0
    while i < len(lines):
        line = lines[i]
        m = re.match(r"^(?P<indent>[ \t]*)(?:-\s+)?run:\s*(?P<rest>.*)$", line)
        if not m:
            i += 1
            continue
        base_indent = len(m.group("indent"))
        rest = m.group("rest").strip()
        if rest in ("|", "|-", "|+", ">", ">-", ">+"):
            start = i + 2
            body_lines: List[str] = []
            i += 1
            while i < len(lines):
                cur = lines[i]
                if cur.strip() == "":
                    body_lines.append("")
                    i += 1
                    continue
                cur_indent = len(cur) - len(cur.lstrip(" "))
                if cur_indent <= base_indent:
                    break
                body_lines.append(cur)
                i += 1
            blocks.append((start, "\n".join(body_lines)))
        else:
            blocks.append((i + 1, rest))
            i += 1
    return blocks


class TestReleasePleaseConfigAndScriptCompatibility(unittest.TestCase):
    def test_release_please_manifest_and_config_schema(self) -> None:
        self.assertTrue(RELEASE_PLEASE_MANIFEST.is_file(), "Missing .release-please-manifest.json")
        self.assertTrue(RELEASE_PLEASE_CONFIG.is_file(), "Missing release-please-config.json")

        manifest = json.loads(RELEASE_PLEASE_MANIFEST.read_text(encoding="utf-8"))
        self.assertIn(".", manifest)
        self.assertRegex(manifest["."], r"^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$")
        manifest_tuple = tuple(int(part) for part in manifest["."].split("."))
        self.assertGreaterEqual(manifest_tuple, (5, 3, 0))

        config = json.loads(RELEASE_PLEASE_CONFIG.read_text(encoding="utf-8"))
        self.assertEqual(config.get("release-type"), "simple")
        self.assertEqual(config.get("changelog-path"), "CHANGELOG.md")
        self.assertIs(config.get("include-v-in-tag"), True)
        self.assertIs(config.get("draft"), True)

        root_pkg = (config.get("packages") or {}).get(".") or {}
        self.assertEqual(root_pkg.get("release-type"), "simple")
        self.assertEqual(root_pkg.get("changelog-path"), "CHANGELOG.md")
        extra_files = root_pkg.get("extra-files") or []
        self.assertIn(
            {"type": "generic", "path": "scripts/build-release.sh"},
            extra_files,
        )

    def test_build_release_sh_dual_compatibility_with_release_please_and_cascade(self) -> None:
        manifest = json.loads(RELEASE_PLEASE_MANIFEST.read_text(encoding="utf-8"))
        cur_ver, cur_pins = cascade.read_build_release_pins(BUILD_SCRIPT)
        self.assertEqual(
            cur_ver,
            manifest["."],
            "scripts/build-release.sh DARKMATTER_VERSION default must match .release-please-manifest.json",
        )

        raw_text = BUILD_SCRIPT.read_text(encoding="utf-8")
        marker_lines = [line for line in raw_text.splitlines() if "x-release-please-version" in line]
        self.assertEqual(
            len(marker_lines),
            1,
            f"Expected exactly 1 x-release-please-version inline marker in build-release.sh, found {marker_lines!r}",
        )
        self.assertRegex(
            marker_lines[0],
            r'^VERSION="\$\{DARKMATTER_VERSION:-[0-9]+\.[0-9]+\.[0-9]+\}" # x-release-please-version$',
        )

        # 1. release-please generic update must update ONLY the DARKMATTER_VERSION line and stay cascade-readable.
        with tempfile.TemporaryDirectory() as tmp:
            tmp_script = Path(tmp) / "build-release.sh"
            shutil.copy2(BUILD_SCRIPT, tmp_script)

            rp_updated = _simulate_release_please_generic_update(
                tmp_script.read_text(encoding="utf-8"), "5.4.0"
            )
            tmp_script.write_text(rp_updated, encoding="utf-8")

            ver_after_rp, pins_after_rp = cascade.read_build_release_pins(tmp_script)
            self.assertEqual(ver_after_rp, "5.4.0")
            self.assertEqual(pins_after_rp, cur_pins)
            self.assertIn(
                'VERSION="${DARKMATTER_VERSION:-5.4.0}" # x-release-please-version',
                rp_updated,
            )

            # 2. cascade-upgrade-deps.py update must preserve the `# x-release-please-version` inline marker.
            next_pins = dict(cur_pins)
            next_pins["DECAPOD_VERSION"] = "0.204.0"
            next_pins["PINCHER_EMBEDDED_DECAPOD_VERSION"] = "0.204.0"
            cascade.apply_build_release_pins(tmp_script, "5.4.1", next_pins)

            after_cascade_text = tmp_script.read_text(encoding="utf-8")
            self.assertIn(
                'VERSION="${DARKMATTER_VERSION:-5.4.1}" # x-release-please-version',
                after_cascade_text,
            )

            # 3. A subsequent release-please bump after a cascade update still works cleanly.
            rp_again = _simulate_release_please_generic_update(after_cascade_text, "5.5.0")
            tmp_script.write_text(rp_again, encoding="utf-8")
            ver_final, pins_final = cascade.read_build_release_pins(tmp_script)
            self.assertEqual(ver_final, "5.5.0")
            self.assertEqual(pins_final, next_pins)


class TestReleaseAndCascadeWorkflowContracts(unittest.TestCase):
    def test_release_workflow_contracts_and_zero_hardcoded_pins(self) -> None:
        self.assertTrue(RELEASE_WORKFLOW.is_file(), "Missing .github/workflows/release.yml")
        text = RELEASE_WORKFLOW.read_text(encoding="utf-8")

        required_snippets = [
            "push:",
            "branches:",
            "- main",
            "tags:",
            "- 'v*'",
            "workflow_dispatch:",
            "version:",
            "googleapis/release-please-action@v4",
            "config-file: release-please-config.json",
            "manifest-file: .release-please-manifest.json",
            "CASCADE_APP_ID",
            "CASCADE_APP_PRIVATE_KEY",
            "GH_APP_ID",
            "GH_APP_PRIVATE_KEY",
            "github.token",
            "needs.release-please.outputs.release_created == 'true'",
            "runs-on: macos-15",
            "scripts/build-release.sh",
            "PINCHER_VERSION",
            "PINCHER_COMMIT",
            "PINCHER_EMBEDDED_DECAPOD_VERSION",
            "AMNION_VERSION",
            "AMNION_COMMIT",
            "DECAPOD_VERSION",
            "DECAPOD_COMMIT",
            "MEMORIA_VERSION",
            "pincher-v${PINCHER_VERSION}-darwin-arm64.sha256",
            "amnion-aarch64-apple-darwin.sha256",
            "decapod-${decapod_target}.tar.xz",
            "shasum -a 256",
            "./scripts/build-release.sh",
            "--os darwin",
            "--arch arm64",
            "darkmatter\" --version",
            "darkmatter\" components --json",
            "darkmatter_${VERSION}_darwin_arm64.tar.gz",
            "SHA256SUMS",
            "release-manifest.json",
            "gh release upload",
            "--clobber",
            "DecapodLabs/darkmatter-releases",
            "DARKMATTER_RELEASES_TOKEN",
            "skipped_unconfigured",
            "--draft=false",
            "emit-release-cascade.yml",
        ]
        for needle in required_snippets:
            self.assertIn(needle, text, msg=f"release.yml missing required contract: {needle!r}")

        # Single source of truth: release.yml MUST NOT hardcode current upstream commit SHAs or version defaults.
        _, current_pins = cascade.read_build_release_pins(BUILD_SCRIPT)
        for commit_key in ("PINCHER_COMMIT", "AMNION_COMMIT", "DECAPOD_COMMIT"):
            self.assertNotIn(
                current_pins[commit_key],
                text,
                msg=f"release.yml must read {commit_key} from scripts/build-release.sh rather than hardcoding it",
            )

    def test_cascade_upgrade_workflow_has_scheduled_reconciliation_and_fix_deps(self) -> None:
        text = CASCADE_WORKFLOW.read_text(encoding="utf-8")
        self.assertIn("schedule:", text)
        self.assertRegex(text, r"cron:\s*'31 \*/2 \* \* \*'")
        self.assertIn('fix(deps): cascade runtime pins for v${NEXT_VERSION}', text)
        self.assertIn('pr_title="fix(deps): cascade upstream runtime pins for v${NEXT_VERSION}"', text)

    def test_all_workflows_yaml_valid_and_injection_safe(self) -> None:
        workflows = [RELEASE_WORKFLOW, CASCADE_WORKFLOW, VALIDATE_WORKFLOW, EMIT_WORKFLOW]
        untrusted_expr = re.compile(
            r"\$\{\{\s*(?:inputs\.|github\.event\.|github\.head_ref\b|github\.ref_name\b)"
        )

        for wf in workflows:
            text = wf.read_text(encoding="utf-8")
            # Every run: block must stay free of inline untrusted GitHub expression interpolations.
            for line_no, body in _extract_run_blocks(text):
                self.assertIsNone(
                    untrusted_expr.search(body),
                    msg=f"Unsafe inline GitHub expression inside run: block in {wf.name} near line {line_no}",
                )

            # Validate strict YAML syntax via ruby -ryaml when ruby is installed.
            ruby_bin = shutil.which("ruby")
            if ruby_bin:
                proc = subprocess.run(
                    [ruby_bin, "-ryaml", "-e", "YAML.load_file(ARGV[0])", str(wf)],
                    capture_output=True,
                    text=True,
                    check=False,
                )
                self.assertEqual(
                    proc.returncode,
                    0,
                    msg=f"YAML parse failed for {wf.name}: {proc.stderr}",
                )

    def test_emit_release_cascade_chains_with_release_publish(self) -> None:
        rel_text = RELEASE_WORKFLOW.read_text(encoding="utf-8")
        emit_text = EMIT_WORKFLOW.read_text(encoding="utf-8")
        self.assertIn("release:\n    types: [published]", emit_text)
        self.assertIn("--draft=false", rel_text)
        # Ensure upload and mirror happen BEFORE publishing draft release so emit-release-cascade never races empty assets.
        upload_pos = rel_text.index("Upload verified artifacts to DecapodLabs/darkmatter GitHub Release")
        mirror_pos = rel_text.index("Mirror verified artifacts to DecapodLabs/darkmatter-releases")
        publish_pos = rel_text.index("Publish DecapodLabs/darkmatter GitHub Release")
        self.assertLess(upload_pos, mirror_pos)
        self.assertLess(mirror_pos, publish_pos)


class TestDecapodValidateReleaseOnlyClassifier(unittest.TestCase):
    def _git(self, repo: Path, *args: str) -> str:
        proc = subprocess.run(
            ["git", *args],
            cwd=str(repo),
            capture_output=True,
            text=True,
            check=True,
        )
        return proc.stdout.strip()

    def _run_classifier(
        self,
        repo: Path,
        *,
        event_name: str,
        head_ref: str,
        has_release_label: bool,
        base_sha: str,
        head_sha: str,
    ) -> Tuple[bool, str]:
        script = _extract_validate_classifier_python()
        with tempfile.NamedTemporaryFile("w+", encoding="utf-8", delete=False) as out_f:
            out_path = Path(out_f.name)
        try:
            env = dict(os.environ)
            env.update(
                {
                    "EVENT_NAME": event_name,
                    "HEAD_REF": head_ref,
                    "HAS_RELEASE_LABEL": "true" if has_release_label else "false",
                    "CHANGE_BASE": base_sha,
                    "CHANGE_HEAD": head_sha,
                }
            )
            proc = subprocess.run(
                [sys.executable, "-c", script, str(out_path)],
                cwd=str(repo),
                env=env,
                capture_output=True,
                text=True,
                check=False,
            )
            self.assertEqual(proc.returncode, 0, msg=f"classifier crashed:\n{proc.stderr}")
            kv = out_path.read_text(encoding="utf-8").strip()
            self.assertIn(kv, ("release_only=true", "release_only=false"), msg=f"unexpected output: {kv!r}")
            return kv == "release_only=true", proc.stdout.strip()
        finally:
            out_path.unlink(missing_ok=True)

    def _init_repo(self, tmp_dir: Path) -> Tuple[Path, str]:
        repo = tmp_dir / "repo"
        repo.mkdir()
        self._git(repo, "init", "-b", "main")
        self._git(repo, "config", "user.name", "Test Bot")
        self._git(repo, "config", "user.email", "test@example.com")
        (repo / ".release-please-manifest.json").write_text('{\n  ".": "5.3.0"\n}\n', encoding="utf-8")
        (repo / "CHANGELOG.md").write_text("# Changelog\n", encoding="utf-8")
        (repo / "README.md").write_text("# Darkmatter\n", encoding="utf-8")
        (repo / "scripts").mkdir()
        (repo / "scripts" / "build-release.sh").write_text(
            '#!/usr/bin/env bash\n'
            'VERSION="${DARKMATTER_VERSION:-5.3.0}" # x-release-please-version\n'
            'PINCHER_VERSION="${PINCHER_VERSION:-0.5.0}"\n',
            encoding="utf-8",
        )
        os.chmod(repo / "scripts" / "build-release.sh", 0o755)
        self._git(repo, "add", ".")
        self._git(repo, "commit", "-m", "chore: baseline")
        return repo, self._git(repo, "rev-parse", "HEAD")

    def test_verified_release_only_pr_accepts_strict_allowlist_and_rejects_spoofs(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            repo, base_sha = self._init_repo(Path(tmp))

            # Case 1: Genuine release-please PR updating CHANGELOG.md, .release-please-manifest.json, and DARKMATTER_VERSION only.
            self._git(repo, "checkout", "-b", "release-please--branches--main", base_sha)
            (repo / ".release-please-manifest.json").write_text('{\n  ".": "5.4.0"\n}\n', encoding="utf-8")
            (repo / "CHANGELOG.md").write_text("# Changelog\n\n## [5.4.0]\n- feat: automated release\n", encoding="utf-8")
            (repo / "scripts" / "build-release.sh").write_text(
                '#!/usr/bin/env bash\n'
                'VERSION="${DARKMATTER_VERSION:-5.4.0}" # x-release-please-version\n'
                'PINCHER_VERSION="${PINCHER_VERSION:-0.5.0}"\n',
                encoding="utf-8",
            )
            self._git(repo, "add", ".")
            self._git(repo, "commit", "-m", "chore(main): release 5.4.0")
            head_valid = self._git(repo, "rev-parse", "HEAD")

            ok, msg = self._run_classifier(
                repo,
                event_name="pull_request",
                head_ref="release-please--branches--main",
                has_release_label=False,
                base_sha=base_sha,
                head_sha=head_valid,
            )
            self.assertTrue(ok, msg=f"Expected release_only=true for genuine release-please PR, got: {msg}")

            # Case 1b: release-plz- branch prefix and release label also admitted when diff is strictly allowlisted.
            ok_plz, _ = self._run_classifier(
                repo,
                event_name="pull_request",
                head_ref="release-plz-2026-12-25",
                has_release_label=False,
                base_sha=base_sha,
                head_sha=head_valid,
            )
            self.assertTrue(ok_plz)

            ok_label, _ = self._run_classifier(
                repo,
                event_name="pull_request",
                head_ref="bot/cut-5.4.0",
                has_release_label=True,
                base_sha=base_sha,
                head_sha=head_valid,
            )
            self.assertTrue(ok_label)

            # Negative control A: Normal feature PR with same diff (no release branch prefix, no release label) -> false.
            ok_normal, _ = self._run_classifier(
                repo,
                event_name="pull_request",
                head_ref="feat/my-normal-pr",
                has_release_label=False,
                base_sha=base_sha,
                head_sha=head_valid,
            )
            self.assertFalse(ok_normal)

            # Negative control B: push event -> false.
            ok_push, _ = self._run_classifier(
                repo,
                event_name="push",
                head_ref="release-please--branches--main",
                has_release_label=True,
                base_sha=base_sha,
                head_sha=head_valid,
            )
            self.assertFalse(ok_push)

            # Negative control C: Spoofed release-please branch touching README.md -> false.
            self._git(repo, "checkout", "-b", "spoof-extra-file", head_valid)
            (repo / "README.md").write_text("# Darkmatter sneaked edit\n", encoding="utf-8")
            self._git(repo, "add", "README.md")
            self._git(repo, "commit", "-m", "sneak readme")
            head_extra = self._git(repo, "rev-parse", "HEAD")
            ok_extra, _ = self._run_classifier(
                repo,
                event_name="pull_request",
                head_ref="release-please--branches--main",
                has_release_label=True,
                base_sha=base_sha,
                head_sha=head_extra,
            )
            self.assertFalse(ok_extra)

            # Negative control D: Spoofed release-please branch editing PINCHER_VERSION in build-release.sh -> false.
            self._git(repo, "checkout", "-b", "spoof-pincher", base_sha)
            (repo / "scripts" / "build-release.sh").write_text(
                '#!/usr/bin/env bash\n'
                'VERSION="${DARKMATTER_VERSION:-5.4.0}" # x-release-please-version\n'
                'PINCHER_VERSION="${PINCHER_VERSION:-0.9.9}"\n',
                encoding="utf-8",
            )
            self._git(repo, "add", "scripts/build-release.sh")
            self._git(repo, "commit", "-m", "sneak pincher pin")
            head_pincher = self._git(repo, "rev-parse", "HEAD")
            ok_pincher, _ = self._run_classifier(
                repo,
                event_name="pull_request",
                head_ref="release-please--branches--main",
                has_release_label=True,
                base_sha=base_sha,
                head_sha=head_pincher,
            )
            self.assertFalse(ok_pincher)

            # Negative control E: Shell command injection appended to DARKMATTER_VERSION line -> false.
            self._git(repo, "checkout", "-b", "spoof-shell-inject", base_sha)
            (repo / "scripts" / "build-release.sh").write_text(
                '#!/usr/bin/env bash\n'
                'VERSION="${DARKMATTER_VERSION:-5.4.0}"; id # x-release-please-version\n'
                'PINCHER_VERSION="${PINCHER_VERSION:-0.5.0}"\n',
                encoding="utf-8",
            )
            self._git(repo, "add", "scripts/build-release.sh")
            self._git(repo, "commit", "-m", "sneak shell injection")
            head_inject = self._git(repo, "rev-parse", "HEAD")
            ok_inject, _ = self._run_classifier(
                repo,
                event_name="pull_request",
                head_ref="release-please--branches--main",
                has_release_label=True,
                base_sha=base_sha,
                head_sha=head_inject,
            )
            self.assertFalse(ok_inject)

            # Negative control F: Deleting scripts/build-release.sh -> false.
            self._git(repo, "checkout", "-b", "spoof-delete", base_sha)
            (repo / "scripts" / "build-release.sh").unlink()
            self._git(repo, "add", "-A")
            self._git(repo, "commit", "-m", "delete build script")
            head_del = self._git(repo, "rev-parse", "HEAD")
            ok_del, _ = self._run_classifier(
                repo,
                event_name="pull_request",
                head_ref="release-please--branches--main",
                has_release_label=True,
                base_sha=base_sha,
                head_sha=head_del,
            )
            self.assertFalse(ok_del)

    def test_decapod_validate_workflow_wires_release_only_gate_cleanly(self) -> None:
        text = VALIDATE_WORKFLOW.read_text(encoding="utf-8")
        self.assertIn("id: release_pr", text)
        # Never spoof CHANGE_EVENT=push on pull_request (Decapod enforces CHANGE_EVENT == GITHUB_EVENT_NAME).
        self.assertIn("CHANGE_EVENT: ${{ github.event_name }}", text)
        self.assertNotIn("&& 'push'", text)
        self.assertIn(
            "DECAPOD_VALIDATE_SKIP_FINGERPRINT_GATES: ${{ github.event_name == 'push' && '1' || '' }}",
            text,
        )
        # Decapod Validate and spec-drift steps must skip only when release_only == 'true'.
        self.assertRegex(
            text,
            r"- name: Decapod Validate\n\s+if: steps\.release_pr\.outputs\.release_only != 'true'",
        )
        self.assertIn(
            "if: github.event_name == 'pull_request' && steps.release_pr.outputs.release_only != 'true'",
            text,
        )
        # Explicit release-only governance isolation verification step must run when release_only == 'true'.
        self.assertRegex(
            text,
            r"- name: Verify release-only PR governance isolation\n\s+if: steps\.release_pr\.outputs\.release_only == 'true'",
        )
        self.assertIn(
            'git diff --name-only "${CHANGE_BASE}..${CHANGE_HEAD}" -- .decapod AGENTS.md CLAUDE.md GEMINI.md CODEX.md',
            text,
        )
        self.assertIn('git diff --name-status "${CHANGE_BASE}..${CHANGE_HEAD}"', text)
        self.assertIn("python3 -m unittest discover -s scripts -p 'test_*.py' -v", text)

    def test_public_repo_hygiene_zero_private_references(self) -> None:
        files_to_scan = [
            RELEASE_PLEASE_CONFIG,
            RELEASE_PLEASE_MANIFEST,
            RELEASE_WORKFLOW,
            CASCADE_WORKFLOW,
            VALIDATE_WORKFLOW,
            Path(__file__).resolve(),
        ]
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
