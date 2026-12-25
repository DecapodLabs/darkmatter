#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD_SCRIPT="${ROOT_DIR}/scripts/build-release.sh"

extract_default() {
  local var_name="$1"
  local line
  line="$(grep -E "^${var_name}=\"\\\$\{${var_name}:-[^}]*\}\"" "${BUILD_SCRIPT}" | head -n 1 || true)"
  if [[ -n "${line}" ]]; then
    printf '%s' "${line}" | sed -E "s/^${var_name}=\"\\\$\{${var_name}:-([^}]*)\}\"/\1/"
  fi
}

PINCHER_VERSION="${PINCHER_VERSION:-$(extract_default PINCHER_VERSION)}"
PINCHER_COMMIT="${PINCHER_COMMIT:-$(extract_default PINCHER_COMMIT)}"
PINCHER_EMBEDDED_DECAPOD_VERSION="${PINCHER_EMBEDDED_DECAPOD_VERSION:-$(extract_default PINCHER_EMBEDDED_DECAPOD_VERSION)}"
AMNION_VERSION="${AMNION_VERSION:-$(extract_default AMNION_VERSION)}"
AMNION_COMMIT="${AMNION_COMMIT:-$(extract_default AMNION_COMMIT)}"
DECAPOD_VERSION="${DECAPOD_VERSION:-$(extract_default DECAPOD_VERSION)}"
DECAPOD_COMMIT="${DECAPOD_COMMIT:-$(extract_default DECAPOD_COMMIT)}"
MEMORIA_VERSION_FROM_ENV="${MEMORIA_VERSION:-}"
DECAPOD_EMBEDDED_MEMORIA_VERSION_FROM_ENV="${DECAPOD_EMBEDDED_MEMORIA_VERSION:-}"
DEFAULT_MEMORIA_VERSION="$(extract_default MEMORIA_VERSION)"
MEMORIA_VERSION="${MEMORIA_VERSION_FROM_ENV:-${DECAPOD_EMBEDDED_MEMORIA_VERSION_FROM_ENV:-${DEFAULT_MEMORIA_VERSION}}}"
DECAPOD_EMBEDDED_MEMORIA_VERSION="${DECAPOD_EMBEDDED_MEMORIA_VERSION_FROM_ENV:-}"

MEMORIA_FLAG_SET=0
DECAPOD_EMBEDDED_MEMORIA_FLAG_SET=0

EXPECTED_PINCHER_VERSION="${EXPECTED_PINCHER_VERSION:-}"
EXPECTED_AMNION_VERSION="${EXPECTED_AMNION_VERSION:-}"
EXPECTED_DECAPOD_VERSION="${EXPECTED_DECAPOD_VERSION:-}"
EXPECTED_MEMORIA_VERSION="${EXPECTED_MEMORIA_VERSION:-}"
ALLOW_EMBEDDED_DECAPOD_SKEW="${ALLOW_EMBEDDED_DECAPOD_SKEW:-0}"
CHECK_UPSTREAM_LATEST="${CHECK_UPSTREAM_LATEST:-0}"
UPSTREAM_API_BASE="${GITHUB_API_BASE:-https://api.github.com}"

usage() {
  cat <<EOF
Usage: $0 [options]
  --pincher-version <ver>                    Pinned pincher semver release
  --pincher-commit <sha>                     Pinned pincher 40-char commit SHA
  --pincher-embedded-decapod-version <ver>   Pinned Decapod semver embedded in pincher
  --amnion-version <ver>                     Pinned amnion (crate amnion-ai) semver release
  --amnion-commit <sha>                      Pinned amnion 40-char commit SHA
  --decapod-version <ver>                    Pinned decapod semver release
  --decapod-commit <sha>                     Pinned decapod 40-char commit SHA
  --memoria-version <ver>                    Pinned memoria semver shipped via Decapod release
  --decapod-embedded-memoria-version <ver>   Pinned Memoria semver embedded in Decapod release
  --expected-pincher-version <ver>           Require exact pincher release version
  --expected-amnion-version <ver>            Require exact amnion release version
  --expected-decapod-version <ver>           Require exact decapod release version
  --expected-memoria-version <ver>           Require exact memoria release version
  --allow-embedded-decapod-skew              Opt-in local debug override allowing pincher embedded_decapod != decapod (default: fail-closed)
  --check-upstream-latest                    Query GitHub Releases API for DecapodLabs/{decapod,pincher,amnion,memoria} and fail closed if any pin is older than latest
  --upstream-api-base <url>                  Override GitHub API base URL for --check-upstream-latest (default: https://api.github.com)
  -h, --help                                 Show this help

Exits 0 with status "ok" when all runtime pins are valid semver releases with explicit
40-character commit SHAs, pincher's embedded Decapod matches DECAPOD_VERSION (unless
--allow-embedded-decapod-skew is explicitly supplied), MEMORIA_VERSION (embedded via
Decapod) is valid semver, expected versions match, and (when --check-upstream-latest is
enabled) no pinned version is older than the latest published GitHub release.
Exits 2 with status "blocked" otherwise (fail-closed).
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --pincher-version) PINCHER_VERSION="$2"; shift 2 ;;
    --pincher-commit) PINCHER_COMMIT="$2"; shift 2 ;;
    --pincher-embedded-decapod-version) PINCHER_EMBEDDED_DECAPOD_VERSION="$2"; shift 2 ;;
    --amnion-version) AMNION_VERSION="$2"; shift 2 ;;
    --amnion-commit) AMNION_COMMIT="$2"; shift 2 ;;
    --decapod-version) DECAPOD_VERSION="$2"; shift 2 ;;
    --decapod-commit) DECAPOD_COMMIT="$2"; shift 2 ;;
    --memoria-version) MEMORIA_VERSION="$2"; MEMORIA_FLAG_SET=1; shift 2 ;;
    --decapod-embedded-memoria-version) DECAPOD_EMBEDDED_MEMORIA_VERSION="$2"; DECAPOD_EMBEDDED_MEMORIA_FLAG_SET=1; shift 2 ;;
    --expected-pincher-version) EXPECTED_PINCHER_VERSION="$2"; shift 2 ;;
    --expected-amnion-version) EXPECTED_AMNION_VERSION="$2"; shift 2 ;;
    --expected-decapod-version) EXPECTED_DECAPOD_VERSION="$2"; shift 2 ;;
    --expected-memoria-version) EXPECTED_MEMORIA_VERSION="$2"; shift 2 ;;
    --allow-embedded-decapod-skew) ALLOW_EMBEDDED_DECAPOD_SKEW=1; shift ;;
    --check-upstream-latest) CHECK_UPSTREAM_LATEST=1; shift ;;
    --upstream-api-base) UPSTREAM_API_BASE="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
done

if [[ "${DECAPOD_EMBEDDED_MEMORIA_FLAG_SET}" -eq 1 && "${MEMORIA_FLAG_SET}" -eq 0 && -z "${MEMORIA_VERSION_FROM_ENV}" ]]; then
  MEMORIA_VERSION="${DECAPOD_EMBEDDED_MEMORIA_VERSION}"
fi
if [[ -z "${DECAPOD_EMBEDDED_MEMORIA_VERSION}" ]]; then
  DECAPOD_EMBEDDED_MEMORIA_VERSION="${MEMORIA_VERSION}"
fi

python3 - \
  "${PINCHER_VERSION}" \
  "${PINCHER_COMMIT}" \
  "${PINCHER_EMBEDDED_DECAPOD_VERSION}" \
  "${AMNION_VERSION}" \
  "${AMNION_COMMIT}" \
  "${DECAPOD_VERSION}" \
  "${DECAPOD_COMMIT}" \
  "${MEMORIA_VERSION}" \
  "${DECAPOD_EMBEDDED_MEMORIA_VERSION}" \
  "${EXPECTED_PINCHER_VERSION}" \
  "${EXPECTED_AMNION_VERSION}" \
  "${EXPECTED_DECAPOD_VERSION}" \
  "${EXPECTED_MEMORIA_VERSION}" \
  "${ALLOW_EMBEDDED_DECAPOD_SKEW}" \
  "${CHECK_UPSTREAM_LATEST}" \
  "${UPSTREAM_API_BASE}" <<'PY'
import json
import os
import re
import sys
import urllib.error
import urllib.request

(
    pincher_ver,
    pincher_sha,
    pincher_emb_decapod,
    amnion_ver,
    amnion_sha,
    decapod_ver,
    decapod_sha,
    memoria_ver,
    decapod_emb_memoria,
    exp_pincher,
    exp_amnion,
    exp_decapod,
    exp_memoria,
    allow_skew_raw,
    check_upstream_raw,
    upstream_api_base,
) = sys.argv[1:17]

allow_skew = allow_skew_raw == "1"
check_upstream = check_upstream_raw == "1"

SEMVER_RE = re.compile(
    r"^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$"
)
SHA40_RE = re.compile(r"^[0-9a-f]{40}$")
FORBIDDEN_REFS = {"", "unknown", "main", "master", "latest", "head", "dev"}

blockers = []


def is_valid_semver(val):
    return bool(val) and val.lower() not in FORBIDDEN_REFS and bool(SEMVER_RE.match(val))


def parse_semver(val):
    m = SEMVER_RE.match(val)
    if not m:
        return None
    major, minor, patch = int(m.group(1)), int(m.group(2)), int(m.group(3))
    prerelease = m.group(4) or ""
    if not prerelease:
        return (major, minor, patch, 1, ())
    parts = []
    for ident in prerelease.split("."):
        if ident.isdigit():
            parts.append((0, int(ident)))
        else:
            parts.append((1, ident))
    return (major, minor, patch, 0, tuple(parts))


def fetch_latest_release(repo):
    base = upstream_api_base.rstrip("/")
    url = f"{base}/repos/{repo}/releases/latest"
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "darkmatter-runtime-freshness",
    }
    token = os.environ.get("GITHUB_TOKEN") or os.environ.get("GH_TOKEN") or ""
    if token.strip():
        headers["Authorization"] = f"Bearer {token.strip()}"
    req = urllib.request.Request(url, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            if resp.status != 200:
                return None, f"HTTP {resp.status}"
            raw = resp.read(1 << 20)
    except urllib.error.HTTPError as exc:
        return None, f"HTTP {exc.code}"
    except Exception as exc:
        return None, str(exc)
    try:
        doc = json.loads(raw.decode("utf-8"))
    except Exception:
        return None, "invalid JSON response"
    if not isinstance(doc, dict):
        return None, "unexpected JSON payload"
    tag = str(doc.get("tag_name") or "").strip()
    if tag.startswith(("v", "V")):
        tag = tag[1:]
    if not is_valid_semver(tag):
        return None, f"invalid tag_name '{doc.get('tag_name')}'"
    return tag, None


def check_upstream_version(name, repo, version, comp_blockers, entry):
    if not check_upstream:
        return
    latest_ver, err = fetch_latest_release(repo)
    if err is not None:
        comp_blockers.append(
            f"{name}: failed to query latest published release from {repo} ({err})"
        )
        entry["upstream_latest_error"] = err
        return
    entry["upstream_latest"] = latest_ver
    cur_parsed = parse_semver(version)
    lat_parsed = parse_semver(latest_ver)
    if cur_parsed is not None and lat_parsed is not None and cur_parsed < lat_parsed:
        comp_blockers.append(
            f"{name}: pinned version '{version}' is older than latest published release '{latest_ver}' ({repo})"
        )


def check_component(name, crate, binary, repo, version, commit, expected_ver, require_commit=True, extra=None):
    comp_blockers = []
    if not is_valid_semver(version):
        comp_blockers.append(
            f"{name}: version '{version}' is not a valid semver release pin"
        )
    if require_commit:
        if not commit or commit.lower() in FORBIDDEN_REFS or not SHA40_RE.match(commit):
            comp_blockers.append(
                f"{name}: commit '{commit}' must be an explicit 40-char lowercase hex SHA (never 'unknown' or unverified branch ref)"
            )
    if expected_ver and version != expected_ver:
        comp_blockers.append(
            f"{name}: pinned version '{version}' does not match expected release '{expected_ver}'"
        )
    if name == "pincher":
        if not is_valid_semver(pincher_emb_decapod):
            comp_blockers.append(
                f"pincher: embedded_decapod '{pincher_emb_decapod}' is not a valid semver release pin"
            )
        elif is_valid_semver(decapod_ver) and pincher_emb_decapod != decapod_ver and not allow_skew:
            comp_blockers.append(
                f"pincher: embedded_decapod '{pincher_emb_decapod}' does not match decapod '{decapod_ver}' (pass --allow-embedded-decapod-skew only for explicit local debugging)"
            )
    if name == "decapod":
        if not is_valid_semver(decapod_emb_memoria):
            comp_blockers.append(
                f"decapod: embedded_memoria '{decapod_emb_memoria}' is not a valid semver release pin"
            )
        elif is_valid_semver(memoria_ver) and decapod_emb_memoria != memoria_ver:
            comp_blockers.append(
                f"decapod: embedded_memoria '{decapod_emb_memoria}' does not match MEMORIA_VERSION '{memoria_ver}'"
            )

    entry = {
        "crate": crate,
        "binary": binary,
        "repo": repo,
        "version": version,
    }
    if require_commit:
        entry["commit"] = commit
    if expected_ver:
        entry["expected_version"] = expected_ver
    if extra:
        entry.update(extra)

    check_upstream_version(name, repo, version, comp_blockers, entry)
    entry["status"] = "blocked" if comp_blockers else "ok"
    blockers.extend(comp_blockers)
    return entry


components = {
    "pincher": check_component(
        "pincher",
        "pincher",
        "pincher",
        "DecapodLabs/pincher",
        pincher_ver,
        pincher_sha,
        exp_pincher,
        extra={
            "embedded_decapod": pincher_emb_decapod,
            "embedded_decapod_matches_decapod": bool(pincher_emb_decapod and pincher_emb_decapod == decapod_ver),
        },
    ),
    "amnion": check_component(
        "amnion",
        "amnion-ai",
        "amnion",
        "DecapodLabs/amnion",
        amnion_ver,
        amnion_sha,
        exp_amnion,
    ),
    "decapod": check_component(
        "decapod",
        "decapod",
        "decapod",
        "DecapodLabs/decapod",
        decapod_ver,
        decapod_sha,
        exp_decapod,
        extra={"embedded_memoria": decapod_emb_memoria},
    ),
    "memoria": check_component(
        "memoria",
        "memoria-core",
        None,
        "DecapodLabs/memoria",
        memoria_ver,
        "",
        exp_memoria,
        require_commit=False,
        extra={"shipped_via": "decapod"},
    ),
}

blocked = len(blockers) > 0
payload = {
    "schema_version": "darkmatter.runtime_freshness.v1",
    "status": "blocked" if blocked else "ok",
    "blocked": blocked,
    "embedded_decapod_skew_allowed": allow_skew,
    "upstream_latest_checked": check_upstream,
    "components": components,
    "blockers": blockers,
}
print(json.dumps(payload, indent=2))
sys.exit(2 if blocked else 0)
PY
