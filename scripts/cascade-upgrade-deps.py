#!/usr/bin/env python3
"""Tier 3 Dependency Cascade Receiver & Auto-Upgrader for DecapodLabs/darkmatter.

Independently verifies latest stable GitHub Releases, exact 40-character commit SHAs
(dereferencing annotated git tags), crates.io publication parity, and Pincher's
embedded ``decapod_kernel`` dependency at Pincher's latest release tag (zero trust in
external repository_dispatch payloads).

Enforces the DecapodLabs diamond invariant fail-closed:
  - pincher.Cargo.toml[decapod_kernel] == latest_decapod
  - Exits 2 with structured JSON ``status: "waiting_on_diamond"`` and zero file edits
    whenever skew exists (unless ``--allow-embedded-decapod-skew`` is explicitly set).

Enforces strict monotonicity (downgrade refusal -> exit 4, zero edits) and idempotency
(already-converged pins -> exit 0, ``status: "converged"``, zero edits).

Python 3.9+ standard library only (zero third-party dependencies).
"""
from __future__ import annotations

import argparse
import base64
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Dict, List, Optional, Sequence, Tuple

SCHEMA_VERSION = "darkmatter.cascade_upgrade.v1"
USER_AGENT = "DecapodLabs-Darkmatter-Cascade/1.0 (+https://github.com/DecapodLabs/darkmatter)"

GITHUB_API_BASE = "https://api.github.com"
CRATES_API_BASE = "https://crates.io/api/v1"

REPO_ROOT = Path(__file__).resolve().parent.parent
DEFAULT_BUILD_SCRIPT = REPO_ROOT / "scripts" / "build-release.sh"
DEFAULT_INTERFACES_SPEC = REPO_ROOT / ".decapod" / "managed" / "specs" / "INTERFACES.md"

SPEC_PINS_START = "<!-- darkmatter-runtime-pins:start -->"
SPEC_PINS_END = "<!-- darkmatter-runtime-pins:end -->"

EXIT_OK = 0
EXIT_ERROR = 1
EXIT_WAITING_ON_DIAMOND = 2
EXIT_WAITING_ON_UPSTREAM = 3
EXIT_DOWNGRADE_REFUSED = 4

SEMVER_RE = re.compile(r"^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$")
SHA40_RE = re.compile(r"^[0-9a-f]{40}$")

# Canonical public upstream release metadata matching Phase 1 release-graph.json.
UPSTREAM_PACKAGES: Dict[str, Dict[str, Any]] = {
    "decapod": {
        "repo": "DecapodLabs/decapod",
        "crates": ["decapod"],
        "required_assets": [
            "decapod-aarch64-apple-darwin.tar.xz",
            "decapod-aarch64-apple-darwin.tar.xz.sha256",
            "decapod-x86_64-apple-darwin.tar.xz",
            "decapod-x86_64-apple-darwin.tar.xz.sha256",
            "decapod-aarch64-unknown-linux-gnu.tar.xz",
            "decapod-aarch64-unknown-linux-gnu.tar.xz.sha256",
            "decapod-x86_64-unknown-linux-gnu.tar.xz",
            "decapod-x86_64-unknown-linux-gnu.tar.xz.sha256",
        ],
    },
    "pincher": {
        "repo": "DecapodLabs/pincher",
        "crates": ["pincher"],
        "required_assets": [
            "pincher",
            "pincher-v{version}-darwin-arm64.sha256",
        ],
    },
    "amnion": {
        "repo": "DecapodLabs/amnion",
        "crates": ["amnion-ai"],
        "required_assets": [
            "amnion",
            "amnion.sha256",
            "amnion-aarch64-apple-darwin",
            "amnion-aarch64-apple-darwin.sha256",
        ],
    },
    "memoria": {
        "repo": "DecapodLabs/memoria",
        "crates": ["memoria-core", "memoria-ai"],
        "required_assets": [
            "SHA256SUMS.txt",
            "memoria-v{version}-aarch64-apple-darwin.tar.gz",
            "memoria-v{version}-x86_64-apple-darwin.tar.gz",
            "memoria-v{version}-aarch64-unknown-linux-gnu.tar.gz",
            "memoria-v{version}-x86_64-unknown-linux-gnu.tar.gz",
        ],
    },
}

PIN_KEYS_ORDER: Tuple[str, ...] = (
    "PINCHER_VERSION",
    "PINCHER_COMMIT",
    "PINCHER_EMBEDDED_DECAPOD_VERSION",
    "AMNION_VERSION",
    "AMNION_COMMIT",
    "DECAPOD_VERSION",
    "DECAPOD_COMMIT",
    "MEMORIA_VERSION",
)

SEMVER_PIN_KEYS: Tuple[str, ...] = (
    "PINCHER_VERSION",
    "PINCHER_EMBEDDED_DECAPOD_VERSION",
    "AMNION_VERSION",
    "DECAPOD_VERSION",
    "MEMORIA_VERSION",
)

COMMIT_PIN_KEYS: Tuple[str, ...] = (
    "PINCHER_COMMIT",
    "AMNION_COMMIT",
    "DECAPOD_COMMIT",
)


class CascadeError(RuntimeError):
    """Raised on malformed build scripts, fixtures, or unrecoverable API failures."""


def parse_semver(value: str) -> Tuple[int, int, int]:
    if not isinstance(value, str):
        raise ValueError(f"Invalid semver: {value!r}")
    match = SEMVER_RE.fullmatch(value.strip())
    if not match:
        raise ValueError(f"Invalid strict semver X.Y.Z: {value!r}")
    return (int(match.group(1)), int(match.group(2)), int(match.group(3)))


def bump_patch(version: str) -> str:
    major, minor, patch = parse_semver(version)
    return f"{major}.{minor}.{patch + 1}"


def is_sha40(value: Any) -> bool:
    return isinstance(value, str) and bool(SHA40_RE.fullmatch(value))


def format_utc_now() -> str:
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def _normalize_cargo_version(raw: str) -> str:
    cleaned = raw.strip().lstrip("=^~>< ")
    parse_semver(cleaned)
    return cleaned


def parse_cargo_dep_version(content: str, key: str) -> str:
    """Extract a dependency's strict X.Y.Z semver version from Cargo.toml."""
    escaped = re.escape(key)

    # 1) Direct string assignment: `key = "=0.201.2"`
    m_str = re.search(rf'^\s*{escaped}\s*=\s*["\']([^"\']+)["\']', content, re.M)
    if m_str:
        return _normalize_cargo_version(m_str.group(1))

    # 2) Inline table assignment: `key = { package = "decapod", version = "=0.201.2", ... }`
    m_inline = re.search(rf'^\s*{escaped}\s*=\s*\{{([^}}]+)\}}', content, re.M)
    if m_inline:
        m_ver = re.search(r'\bversion\s*=\s*["\']([^"\']+)["\']', m_inline.group(1))
        if m_ver:
            return _normalize_cargo_version(m_ver.group(1))

    # 3) Table header: `[dependencies.<key>]` or `[workspace.dependencies.<key>]`
    header_re = re.compile(
        rf'^\s*\[(?:workspace\.)?dependencies\.{escaped}\]\s*$', re.M
    )
    m_hdr = header_re.search(content)
    if m_hdr:
        rest = content[m_hdr.end():]
        next_hdr = re.search(r'^\s*\[', rest, re.M)
        section = rest[: next_hdr.start()] if next_hdr else rest
        m_ver = re.search(r'^\s*version\s*=\s*["\']([^"\']+)["\']', section, re.M)
        if m_ver:
            return _normalize_cargo_version(m_ver.group(1))

    raise CascadeError(f"Could not find Cargo.toml semver version for dependency {key!r}")


def is_stable_release(release: Dict[str, Any]) -> bool:
    if not isinstance(release, dict):
        return False
    tag = str(release.get("tag_name") or "").strip()
    return (
        not bool(release.get("draft", False))
        and not bool(release.get("prerelease", False))
        and tag.startswith("v")
        and bool(SEMVER_RE.fullmatch(tag[1:]))
    )


def select_latest_stable_release(releases: Sequence[Dict[str, Any]]) -> Optional[Dict[str, Any]]:
    stable = [rel for rel in releases if is_stable_release(rel)]
    if not stable:
        return None
    return max(stable, key=lambda rel: parse_semver(str(rel["tag_name"])[1:]))


def check_required_assets(
    required_patterns: Sequence[str], release: Optional[Dict[str, Any]]
) -> List[str]:
    if not required_patterns:
        return []
    if release is None:
        return list(required_patterns)
    tag = str(release.get("tag_name") or "")
    version = tag[1:] if tag.startswith("v") else tag
    present = {
        str(asset.get("name") or "")
        for asset in (release.get("assets") or [])
        if isinstance(asset, dict)
    }
    missing: List[str] = []
    for pattern in required_patterns:
        expected = pattern.replace("{version}", version)
        if expected not in present:
            missing.append(expected)
    return missing


# ---------------------------------------------------------------------------
# build-release.sh pin reader & deterministic updater
# ---------------------------------------------------------------------------


def _build_line_pattern(var_name: str, env_name: Optional[str] = None) -> re.Pattern[str]:
    env_var = env_name or var_name
    return re.compile(
        rf'^(?P<prefix>{re.escape(var_name)}="\$\{{{re.escape(env_var)}:-)(?P<val>[^}}]*)(?P<suffix>\}}"(?:[ \t]+#[^\n]*)?)$',
        re.M,
    )


def read_build_release_pins(build_script: Path) -> Tuple[str, Dict[str, str]]:
    if not build_script.is_file():
        raise CascadeError(f"build script not found: {build_script}")
    content = build_script.read_text(encoding="utf-8")

    ver_matches = list(_build_line_pattern("VERSION", "DARKMATTER_VERSION").finditer(content))
    if len(ver_matches) != 1:
        raise CascadeError(
            f"Expected exactly 1 VERSION=\"${{DARKMATTER_VERSION:-...}}\" line in {build_script}, found {len(ver_matches)}"
        )
    darkmatter_version = ver_matches[0].group("val").strip()
    parse_semver(darkmatter_version)

    pins: Dict[str, str] = {}
    for key in PIN_KEYS_ORDER:
        matches = list(_build_line_pattern(key).finditer(content))
        if len(matches) != 1:
            raise CascadeError(
                f"Expected exactly 1 {key}=\"${{{key}:-...}}\" line in {build_script}, found {len(matches)}"
            )
        val = matches[0].group("val").strip()
        if key in SEMVER_PIN_KEYS:
            parse_semver(val)
        elif key in COMMIT_PIN_KEYS:
            if not is_sha40(val):
                raise CascadeError(
                    f"Current {key} in {build_script} is not a 40-char lowercase hex SHA: {val!r}"
                )
        pins[key] = val

    return darkmatter_version, pins


def _atomic_write_preserving_mode(target: Path, content: str) -> None:
    st = target.stat()
    fd, tmp_name = tempfile.mkstemp(
        prefix=f".{target.name}.", suffix=".tmp", dir=str(target.parent)
    )
    tmp_path = Path(tmp_name)
    try:
        with os.fdopen(fd, "w", encoding="utf-8", newline="\n") as handle:
            handle.write(content)
        shutil.copymode(target, tmp_path)
        os.chmod(tmp_path, st.st_mode)
        os.replace(tmp_path, target)
    except Exception:
        try:
            tmp_path.unlink(missing_ok=True)
        except Exception:
            pass
        raise


def apply_build_release_pins(
    build_script: Path, next_version: str, next_pins: Dict[str, str]
) -> None:
    parse_semver(next_version)
    for key in SEMVER_PIN_KEYS:
        parse_semver(next_pins[key])
    for key in COMMIT_PIN_KEYS:
        if not is_sha40(next_pins[key]):
            raise CascadeError(f"Refusing to write non-40-char SHA for {key}: {next_pins[key]!r}")

    content = build_script.read_text(encoding="utf-8")
    replacements: List[Tuple[re.Pattern[str], str, str]] = [
        (_build_line_pattern("VERSION", "DARKMATTER_VERSION"), next_version, "VERSION")
    ]
    for key in PIN_KEYS_ORDER:
        replacements.append((_build_line_pattern(key), next_pins[key], key))

    updated = content
    for pattern, new_val, label in replacements:
        updated, count = pattern.subn(
            lambda m, v=new_val: f"{m.group('prefix')}{v}{m.group('suffix')}",
            updated,
        )
        if count != 1:
            raise CascadeError(
                f"Deterministic update failed for {label} in {build_script}: matched {count} times"
            )

    _atomic_write_preserving_mode(build_script, updated)

    # Read back and verify post-condition.
    verified_ver, verified_pins = read_build_release_pins(build_script)
    if verified_ver != next_version or verified_pins != next_pins:
        raise CascadeError("Post-write verification of build-release.sh failed")


def render_spec_pins_block(next_version: str, next_pins: Dict[str, str]) -> str:
    lines = [
        SPEC_PINS_START,
        f"- **Default Darkmatter release version (`DARKMATTER_VERSION`):** `{next_version}`",
        f"- **Decapod (`DECAPOD_VERSION` / `DECAPOD_COMMIT`):** `{next_pins['DECAPOD_VERSION']}` (`{next_pins['DECAPOD_COMMIT']}`)",
        f"- **Pincher (`PINCHER_VERSION` / `PINCHER_COMMIT` / `PINCHER_EMBEDDED_DECAPOD_VERSION`):** `{next_pins['PINCHER_VERSION']}` (`{next_pins['PINCHER_COMMIT']}`, embedded Decapod `{next_pins['PINCHER_EMBEDDED_DECAPOD_VERSION']}`)",
        f"- **Amnion (`AMNION_VERSION` / `AMNION_COMMIT`):** `{next_pins['AMNION_VERSION']}` (`{next_pins['AMNION_COMMIT']}`)",
        f"- **Memoria (`MEMORIA_VERSION`, shipped via Decapod):** `{next_pins['MEMORIA_VERSION']}`",
        SPEC_PINS_END,
    ]
    return "\n".join(lines)


def update_interfaces_spec_pins(
    specs_file: Path, next_version: str, next_pins: Dict[str, str]
) -> bool:
    """Update only the explicit authored runtime-pins marker block in INTERFACES.md."""
    if not specs_file.is_file():
        raise CascadeError(f"Specs file not found: {specs_file}")
    content = specs_file.read_text(encoding="utf-8")
    start_idx = content.find(SPEC_PINS_START)
    end_idx = content.find(SPEC_PINS_END)
    if start_idx == -1 or end_idx == -1 or end_idx < start_idx:
        raise CascadeError(
            f"Specs file {specs_file} missing bounded markers {SPEC_PINS_START!r} ... {SPEC_PINS_END!r}"
        )
    replacement = render_spec_pins_block(next_version, next_pins)
    updated = content[:start_idx] + replacement + content[end_idx + len(SPEC_PINS_END):]
    if updated == content:
        return False
    _atomic_write_preserving_mode(specs_file, updated)
    return True


# ---------------------------------------------------------------------------
# Independent upstream resolvers (Live GitHub + crates.io, or Fixture JSON)
# ---------------------------------------------------------------------------


def _discover_github_token() -> Optional[str]:
    for env_key in ("GITHUB_TOKEN", "GH_TOKEN"):
        val = (os.environ.get(env_key) or "").strip()
        if val:
            return val
    gh_path = shutil.which("gh")
    if not gh_path:
        return None
    try:
        proc = subprocess.run(
            [gh_path, "auth", "token"],
            check=False,
            capture_output=True,
            text=True,
            timeout=5,
        )
        if proc.returncode == 0 and proc.stdout.strip():
            return proc.stdout.strip()
    except Exception:
        return None
    return None


class UpstreamResolver:
    def fetch_releases(self, repo: str) -> List[Dict[str, Any]]:
        raise NotImplementedError

    def resolve_tag_commit_sha(self, repo: str, tag: str) -> Optional[str]:
        raise NotImplementedError

    def fetch_crate_version(self, crate_name: str) -> Optional[str]:
        raise NotImplementedError

    def fetch_file(self, repo: str, path: str, ref: str) -> str:
        raise NotImplementedError


class LiveUpstreamResolver(UpstreamResolver):
    def __init__(
        self,
        github_api_base: str = GITHUB_API_BASE,
        crates_api_base: str = CRATES_API_BASE,
        token: Optional[str] = None,
        timeout: int = 20,
    ) -> None:
        self.github_api_base = github_api_base.rstrip("/")
        self.crates_api_base = crates_api_base.rstrip("/")
        self.token = token if token is not None else _discover_github_token()
        self.timeout = timeout

    def _github_headers(self) -> Dict[str, str]:
        headers = {
            "Accept": "application/vnd.github+json",
            "X-GitHub-Api-Version": "2022-11-28",
            "User-Agent": USER_AGENT,
        }
        if self.token:
            headers["Authorization"] = f"Bearer {self.token}"
        return headers

    def _get_json(self, url: str, headers: Dict[str, str]) -> Any:
        req = urllib.request.Request(url, headers=headers, method="GET")
        with urllib.request.urlopen(req, timeout=self.timeout) as resp:
            return json.loads(resp.read().decode("utf-8"))

    def fetch_releases(self, repo: str) -> List[Dict[str, Any]]:
        url = f"{self.github_api_base}/repos/{repo}/releases?per_page=20"
        data = self._get_json(url, self._github_headers())
        if not isinstance(data, list):
            raise CascadeError(f"Unexpected GitHub releases payload for {repo}")
        return data

    def resolve_tag_commit_sha(self, repo: str, tag: str) -> Optional[str]:
        quoted_tag = urllib.parse.quote(tag, safe="")
        url = f"{self.github_api_base}/repos/{repo}/git/ref/tags/{quoted_tag}"
        try:
            data = self._get_json(url, self._github_headers())
        except urllib.error.HTTPError as exc:
            if exc.code == 404:
                return None
            raise

        ref_obj: Optional[Dict[str, Any]] = None
        if isinstance(data, list):
            expected_ref = f"refs/tags/{tag}"
            for item in data:
                if isinstance(item, dict) and item.get("ref") == expected_ref:
                    ref_obj = item
                    break
        elif isinstance(data, dict):
            ref_obj = data

        if not ref_obj or not isinstance(ref_obj.get("object"), dict):
            return None

        obj = ref_obj["object"]
        obj_type = str(obj.get("type") or "")
        obj_sha = str(obj.get("sha") or "").strip().lower()

        # Dereference annotated tags to their underlying commit SHA.
        hops = 0
        while obj_type == "tag" and hops < 5:
            hops += 1
            if not is_sha40(obj_sha):
                return None
            tag_url = f"{self.github_api_base}/repos/{repo}/git/tags/{obj_sha}"
            tag_data = self._get_json(tag_url, self._github_headers())
            if not isinstance(tag_data, dict) or not isinstance(tag_data.get("object"), dict):
                return None
            inner = tag_data["object"]
            obj_type = str(inner.get("type") or "")
            obj_sha = str(inner.get("sha") or "").strip().lower()

        if obj_type != "commit" or not is_sha40(obj_sha):
            return None
        return obj_sha

    def fetch_crate_version(self, crate_name: str) -> Optional[str]:
        quoted = urllib.parse.quote(crate_name, safe="")
        url = f"{self.crates_api_base}/crates/{quoted}"
        headers = {"Accept": "application/json", "User-Agent": USER_AGENT}
        try:
            data = self._get_json(url, headers)
        except urllib.error.HTTPError as exc:
            if exc.code == 404:
                return None
            raise
        crate = data.get("crate") if isinstance(data, dict) else None
        if not isinstance(crate, dict):
            return None
        ver = crate.get("max_stable_version") or crate.get("max_version")
        return str(ver).strip() if ver else None

    def fetch_file(self, repo: str, path: str, ref: str) -> str:
        quoted_path = urllib.parse.quote(path, safe="/")
        quoted_ref = urllib.parse.quote(ref, safe="")
        url = f"{self.github_api_base}/repos/{repo}/contents/{quoted_path}?ref={quoted_ref}"
        data = self._get_json(url, self._github_headers())
        if not isinstance(data, dict) or "content" not in data:
            raise CascadeError(f"Unexpected GitHub contents payload for {repo}:{path}@{ref}")
        encoding = data.get("encoding", "base64")
        if encoding != "base64":
            raise CascadeError(f"Unsupported encoding {encoding!r} for {repo}:{path}@{ref}")
        return base64.b64decode(data["content"]).decode("utf-8")


class FixtureUpstreamResolver(UpstreamResolver):
    """Offline deterministic resolver backed by --fixtures-json for unit tests."""

    def __init__(self, fixture_data: Dict[str, Any]) -> None:
        if not isinstance(fixture_data, dict):
            raise CascadeError("Fixtures JSON root must be an object")
        self.data = fixture_data

    @classmethod
    def from_path(cls, path: Path) -> "FixtureUpstreamResolver":
        try:
            raw = json.loads(path.read_text(encoding="utf-8"))
        except Exception as exc:
            raise CascadeError(f"Failed to load fixtures JSON {path}: {exc}") from exc
        return cls(raw)

    def fetch_releases(self, repo: str) -> List[Dict[str, Any]]:
        releases_map = self.data.get("releases") or {}
        entries = releases_map.get(repo, [])
        if not isinstance(entries, list):
            raise CascadeError(f"Fixture releases for {repo} must be a list")
        return entries

    def resolve_tag_commit_sha(self, repo: str, tag: str) -> Optional[str]:
        commits_map = self.data.get("tag_commits") or {}
        val = commits_map.get(f"{repo}@{tag}")
        if val is None:
            return None
        s = str(val).strip().lower()
        return s if is_sha40(s) else None

    def fetch_crate_version(self, crate_name: str) -> Optional[str]:
        crates_map = self.data.get("crates") or {}
        val = crates_map.get(crate_name)
        return str(val).strip() if val is not None else None

    def fetch_file(self, repo: str, path: str, ref: str) -> str:
        files_map = self.data.get("files") or {}
        key = f"{repo}@{ref}:{path}"
        if key not in files_map:
            raise CascadeError(f"Fixture missing file entry {key!r}")
        return str(files_map[key])


# ---------------------------------------------------------------------------
# Core evaluation & upgrade orchestration
# ---------------------------------------------------------------------------


def evaluate_upstream(resolver: UpstreamResolver) -> Tuple[Dict[str, Dict[str, Any]], List[str]]:
    """Independently resolve and verify all 4 upstream packages and Pincher's Cargo.toml."""
    upstream: Dict[str, Dict[str, Any]] = {}
    blockers: List[str] = []

    for pkg_name, spec in UPSTREAM_PACKAGES.items():
        repo = spec["repo"]
        crates = spec["crates"]
        req_assets = spec["required_assets"]

        releases = resolver.fetch_releases(repo)
        latest = select_latest_stable_release(releases)
        tag = str(latest["tag_name"]) if latest else None
        version = tag[1:] if tag else None
        published_at = latest.get("published_at") if latest else None
        missing_assets = check_required_assets(req_assets, latest)

        commit_sha: Optional[str] = None
        if tag:
            commit_sha = resolver.resolve_tag_commit_sha(repo, tag)

        crate_versions: Dict[str, Optional[str]] = {}
        missing_or_skewed_crates: List[str] = []
        for crate_name in crates:
            cver = resolver.fetch_crate_version(crate_name)
            crate_versions[crate_name] = cver
            if cver is None:
                missing_or_skewed_crates.append(f"{crate_name} (not published on crates.io)")
            elif not SEMVER_RE.fullmatch(cver):
                missing_or_skewed_crates.append(f"{crate_name} (non-stable crates.io version {cver})")
            elif version and cver != version:
                missing_or_skewed_crates.append(
                    f"{crate_name} (crates.io {cver} != GitHub release {version})"
                )

        pkg_blockers: List[str] = []
        if latest is None:
            pkg_blockers.append(f"{pkg_name}: no stable GitHub release found in {repo}")
        else:
            if missing_assets:
                pkg_blockers.append(
                    f"{pkg_name}: release {tag} missing required assets: {', '.join(missing_assets)}"
                )
            if not commit_sha or not is_sha40(commit_sha):
                pkg_blockers.append(
                    f"{pkg_name}: unable to resolve 40-char commit SHA for tag {tag} in {repo}"
                )
        if missing_or_skewed_crates:
            pkg_blockers.append(
                f"{pkg_name}: crates.io verification incomplete: {', '.join(missing_or_skewed_crates)}"
            )

        entry: Dict[str, Any] = {
            "repo": repo,
            "tag": tag,
            "version": version,
            "commit": commit_sha,
            "published_at": published_at,
            "crates": crate_versions,
            "missing_assets": missing_assets,
            "missing_crates": missing_or_skewed_crates,
        }

        if pkg_name == "pincher":
            embedded_decapod: Optional[str] = None
            if tag:
                try:
                    cargo_toml = resolver.fetch_file(repo, "Cargo.toml", ref=tag)
                    embedded_decapod = parse_cargo_dep_version(cargo_toml, "decapod_kernel")
                except Exception as exc:
                    pkg_blockers.append(
                        f"pincher: failed to read decapod_kernel version from Cargo.toml@{tag}: {exc}"
                    )
            entry["embedded_decapod"] = embedded_decapod

        entry["verified"] = len(pkg_blockers) == 0
        entry["blockers"] = pkg_blockers
        upstream[pkg_name] = entry
        blockers.extend(pkg_blockers)

    return upstream, blockers


def _display_path(path: Path) -> str:
    try:
        return path.resolve().relative_to(REPO_ROOT.resolve()).as_posix()
    except ValueError:
        return str(path)


def run_cascade_upgrade(
    resolver: UpstreamResolver,
    build_script: Path = DEFAULT_BUILD_SCRIPT,
    *,
    apply: bool = False,
    target_version: Optional[str] = None,
    allow_embedded_decapod_skew: bool = False,
    update_specs: bool = False,
    specs_file: Path = DEFAULT_INTERFACES_SPEC,
) -> Tuple[Dict[str, Any], int]:
    """Run independent verification and optionally apply pin updates.

    Returns ``(result_dict, exit_code)``.
    """
    if target_version is not None:
        target_version = target_version.strip()
        if target_version == "":
            target_version = None
        else:
            parse_semver(target_version)

    previous_version, previous_pins = read_build_release_pins(build_script)
    upstream, upstream_blockers = evaluate_upstream(resolver)

    base_payload: Dict[str, Any] = {
        "schema_version": SCHEMA_VERSION,
        "checked_at": format_utc_now(),
        "build_script": _display_path(build_script),
        "applied": False,
        "specs_updated": False,
        "previous_version": previous_version,
        "previous_pins": previous_pins,
        "upstream": upstream,
    }

    # 1. Fail closed if any upstream package is not fully published and verified.
    if upstream_blockers:
        payload = dict(base_payload)
        payload.update(
            {
                "status": "waiting_on_upstream",
                "next_version": previous_version,
                "next_pins": previous_pins,
                "changes": {},
                "diamond_invariant": {
                    "satisfied": False,
                    "allow_skew": allow_embedded_decapod_skew,
                    "reason": "Skipped until all 4 upstream packages pass release and crates.io verification",
                },
                "blockers": upstream_blockers,
            }
        )
        return payload, EXIT_WAITING_ON_UPSTREAM

    latest_decapod = str(upstream["decapod"]["version"])
    latest_pincher = str(upstream["pincher"]["version"])
    pincher_embedded_decapod = str(upstream["pincher"]["embedded_decapod"])

    diamond_satisfied = pincher_embedded_decapod == latest_decapod
    diamond_info: Dict[str, Any] = {
        "satisfied": diamond_satisfied,
        "allow_skew": allow_embedded_decapod_skew,
        "pincher_version": latest_pincher,
        "pincher_embedded_decapod": pincher_embedded_decapod,
        "latest_decapod": latest_decapod,
    }

    # 2. Enforce the diamond invariant fail-closed (exit 2, zero edits).
    if not diamond_satisfied and not allow_embedded_decapod_skew:
        diamond_info["reason"] = (
            f"Diamond invariant blocked: pincher v{latest_pincher} embeds decapod_kernel "
            f"{pincher_embedded_decapod}, but latest decapod release is {latest_decapod}"
        )
        payload = dict(base_payload)
        payload.update(
            {
                "status": "waiting_on_diamond",
                "next_version": previous_version,
                "next_pins": previous_pins,
                "changes": {},
                "diamond_invariant": diamond_info,
                "blockers": [diamond_info["reason"]],
            }
        )
        return payload, EXIT_WAITING_ON_DIAMOND

    if diamond_satisfied:
        diamond_info["reason"] = (
            f"Diamond invariant satisfied: pincher v{latest_pincher} embeds decapod_kernel "
            f"{pincher_embedded_decapod} == decapod {latest_decapod}"
        )
    else:
        diamond_info["reason"] = (
            f"Diamond skew explicitly overridden (--allow-embedded-decapod-skew): "
            f"pincher v{latest_pincher} embeds decapod_kernel {pincher_embedded_decapod} "
            f"!= decapod {latest_decapod}"
        )

    next_pins: Dict[str, str] = {
        "PINCHER_VERSION": latest_pincher,
        "PINCHER_COMMIT": str(upstream["pincher"]["commit"]),
        "PINCHER_EMBEDDED_DECAPOD_VERSION": pincher_embedded_decapod,
        "AMNION_VERSION": str(upstream["amnion"]["version"]),
        "AMNION_COMMIT": str(upstream["amnion"]["commit"]),
        "DECAPOD_VERSION": latest_decapod,
        "DECAPOD_COMMIT": str(upstream["decapod"]["commit"]),
        "MEMORIA_VERSION": str(upstream["memoria"]["version"]),
    }

    # 3. Refuse any downgrade below current pinned defaults in scripts/build-release.sh.
    downgrades: List[str] = []
    for key in SEMVER_PIN_KEYS:
        cur_val = previous_pins[key]
        nxt_val = next_pins[key]
        if parse_semver(nxt_val) < parse_semver(cur_val):
            downgrades.append(
                f"{key}: refusing downgrade from {cur_val} to {nxt_val}"
            )
    if target_version is not None and parse_semver(target_version) < parse_semver(previous_version):
        downgrades.append(
            f"DARKMATTER_VERSION: refusing downgrade from {previous_version} to {target_version}"
        )

    if downgrades:
        payload = dict(base_payload)
        payload.update(
            {
                "status": "downgrade_refused",
                "next_version": previous_version,
                "next_pins": previous_pins,
                "changes": {},
                "diamond_invariant": diamond_info,
                "downgrades": downgrades,
                "blockers": downgrades,
            }
        )
        return payload, EXIT_DOWNGRADE_REFUSED

    # 4. Idempotent no-op when all runtime pins & commits already match latest upstream.
    changes: Dict[str, Dict[str, str]] = {}
    for key in PIN_KEYS_ORDER:
        if previous_pins[key] != next_pins[key]:
            changes[key] = {"from": previous_pins[key], "to": next_pins[key]}

    if not changes:
        payload = dict(base_payload)
        payload.update(
            {
                "status": "converged",
                "next_version": previous_version,
                "next_pins": next_pins,
                "changes": {},
                "diamond_invariant": diamond_info,
                "blockers": [],
            }
        )
        return payload, EXIT_OK

    # 5. Compute next Darkmatter version (explicit --target-version or patch bump).
    next_version = target_version if target_version is not None else bump_patch(previous_version)

    if not apply:
        payload = dict(base_payload)
        payload.update(
            {
                "status": "dry_run_update",
                "applied": False,
                "next_version": next_version,
                "next_pins": next_pins,
                "changes": changes,
                "diamond_invariant": diamond_info,
                "blockers": [],
            }
        )
        return payload, EXIT_OK

    # 6. Apply deterministic update to scripts/build-release.sh (and optional bounded spec pins).
    apply_build_release_pins(build_script, next_version, next_pins)
    specs_updated = False
    if update_specs:
        specs_updated = update_interfaces_spec_pins(specs_file, next_version, next_pins)

    payload = dict(base_payload)
    payload.update(
        {
            "status": "updated",
            "applied": True,
            "specs_updated": specs_updated,
            "next_version": next_version,
            "next_pins": next_pins,
            "changes": changes,
            "diamond_invariant": diamond_info,
            "blockers": [],
        }
    )
    return payload, EXIT_OK


def render_markdown_summary(result: Dict[str, Any]) -> str:
    status = result.get("status", "unknown")
    diamond = result.get("diamond_invariant") or {}
    prev_ver = result.get("previous_version", "?")
    next_ver = result.get("next_version", "?")
    prev_pins = result.get("previous_pins") or {}
    next_pins = result.get("next_pins") or {}
    changes = result.get("changes") or {}
    blockers = result.get("blockers") or []

    lines: List[str] = [
        "## Darkmatter Dependency Cascade Evaluation",
        "",
        f"- **Status:** `{status}`",
        f"- **Applied:** `{str(bool(result.get('applied'))).lower()}`",
        f"- **Darkmatter Version:** `{prev_ver}` -> `{next_ver}`",
        f"- **Diamond Invariant:** `{diamond.get('reason', 'n/a')}`",
        "",
    ]

    if blockers:
        lines.append("### Blockers")
        lines.append("")
        for item in blockers:
            lines.append(f"- {item}")
        lines.append("")

    lines.extend(
        [
            "### Runtime Pin State",
            "",
            "| Pin | Previous | Resolved | Changed |",
            "| --- | --- | --- | --- |",
        ]
    )
    for key in PIN_KEYS_ORDER:
        p = prev_pins.get(key, "")
        n = next_pins.get(key, "")
        changed = "yes" if key in changes else "no"
        lines.append(f"| `{key}` | `{p}` | `{n}` | {changed} |")
    lines.append("")
    return "\n".join(lines)


def build_arg_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description=(
            "Independently verify DecapodLabs upstream releases, enforce the Pincher/Decapod "
            "diamond invariant, and deterministically update Darkmatter runtime pins."
        )
    )
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument(
        "--dry-run",
        action="store_true",
        default=False,
        help="Evaluate upstream releases and print planned updates without editing files (default).",
    )
    mode.add_argument(
        "--apply",
        action="store_true",
        default=False,
        help="Apply deterministic pin updates to scripts/build-release.sh when ready.",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        default=False,
        help="Emit structured JSON output on stdout.",
    )
    parser.add_argument(
        "--target-version",
        default=None,
        help="Explicit Darkmatter X.Y.Z version instead of automatic patch bump.",
    )
    parser.add_argument(
        "--allow-embedded-decapod-skew",
        action="store_true",
        default=False,
        help="Explicit manual override allowing pincher embedded decapod_kernel != latest decapod.",
    )
    parser.add_argument(
        "--build-script",
        type=Path,
        default=DEFAULT_BUILD_SCRIPT,
        help=f"Path to build-release.sh (default: {DEFAULT_BUILD_SCRIPT})",
    )
    parser.add_argument(
        "--update-specs",
        action="store_true",
        default=False,
        help="Also update the bounded runtime-pins section in INTERFACES.md when applying.",
    )
    parser.add_argument(
        "--specs-file",
        type=Path,
        default=DEFAULT_INTERFACES_SPEC,
        help=f"Path to INTERFACES.md for --update-specs (default: {DEFAULT_INTERFACES_SPEC})",
    )
    parser.add_argument(
        "--fixtures-json",
        type=Path,
        default=None,
        help="Path to offline JSON fixture replacing live GitHub/crates.io API queries.",
    )
    parser.add_argument(
        "--github-api-base",
        default=os.environ.get("GITHUB_API_BASE") or GITHUB_API_BASE,
        help=f"GitHub API base URL (default: {GITHUB_API_BASE})",
    )
    parser.add_argument(
        "--crates-api-base",
        default=os.environ.get("CRATES_API_BASE") or CRATES_API_BASE,
        help=f"crates.io API base URL (default: {CRATES_API_BASE})",
    )
    parser.add_argument(
        "--summary-file",
        type=Path,
        default=None,
        help="Optional Markdown file path (e.g. $GITHUB_STEP_SUMMARY) to append a summary.",
    )
    return parser


def main(argv: Optional[Sequence[str]] = None) -> int:
    parser = build_arg_parser()
    args = parser.parse_args(argv)

    try:
        if args.fixtures_json is not None:
            resolver: UpstreamResolver = FixtureUpstreamResolver.from_path(args.fixtures_json)
        else:
            resolver = LiveUpstreamResolver(
                github_api_base=args.github_api_base,
                crates_api_base=args.crates_api_base,
            )

        result, exit_code = run_cascade_upgrade(
            resolver,
            build_script=args.build_script,
            apply=bool(args.apply),
            target_version=args.target_version,
            allow_embedded_decapod_skew=bool(args.allow_embedded_decapod_skew),
            update_specs=bool(args.update_specs),
            specs_file=args.specs_file,
        )
    except Exception as exc:
        err_payload = {
            "schema_version": SCHEMA_VERSION,
            "checked_at": format_utc_now(),
            "status": "error",
            "applied": False,
            "error": str(exc),
        }
        if args.json:
            print(json.dumps(err_payload, indent=2, sort_keys=True))
        else:
            print(f"error: {exc}", file=sys.stderr)
        return EXIT_ERROR

    if args.summary_file is not None:
        summary_md = render_markdown_summary(result)
        with args.summary_file.open("a", encoding="utf-8") as handle:
            handle.write(summary_md)
            if not summary_md.endswith("\n"):
                handle.write("\n")

    if args.json:
        print(json.dumps(result, indent=2, sort_keys=True))
    else:
        print(render_markdown_summary(result), end="")

    return exit_code


if __name__ == "__main__":
    sys.exit(main())
