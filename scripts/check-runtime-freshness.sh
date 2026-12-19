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

EXPECTED_PINCHER_VERSION="${EXPECTED_PINCHER_VERSION:-}"
EXPECTED_AMNION_VERSION="${EXPECTED_AMNION_VERSION:-}"
EXPECTED_DECAPOD_VERSION="${EXPECTED_DECAPOD_VERSION:-}"

usage() {
  cat <<EOF
Usage: $0 [options]
  --pincher-version <ver>                  Pinned pincher semver release
  --pincher-commit <sha>                   Pinned pincher 40-char commit SHA
  --pincher-embedded-decapod-version <ver> Pinned Decapod semver embedded in pincher
  --amnion-version <ver>                   Pinned amnion (crate amnion-ai) semver release
  --amnion-commit <sha>                    Pinned amnion 40-char commit SHA
  --decapod-version <ver>                  Pinned decapod semver release
  --decapod-commit <sha>                   Pinned decapod 40-char commit SHA
  --expected-pincher-version <ver>         Require exact pincher release version
  --expected-amnion-version <ver>          Require exact amnion release version
  --expected-decapod-version <ver>         Require exact decapod release version
  -h, --help                               Show this help

Exits 0 with status "ok" when all runtime pins are valid semver releases with explicit
40-character commit SHAs and match any expected release versions.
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
    --expected-pincher-version) EXPECTED_PINCHER_VERSION="$2"; shift 2 ;;
    --expected-amnion-version) EXPECTED_AMNION_VERSION="$2"; shift 2 ;;
    --expected-decapod-version) EXPECTED_DECAPOD_VERSION="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
done

python3 - \
  "${PINCHER_VERSION}" \
  "${PINCHER_COMMIT}" \
  "${PINCHER_EMBEDDED_DECAPOD_VERSION}" \
  "${AMNION_VERSION}" \
  "${AMNION_COMMIT}" \
  "${DECAPOD_VERSION}" \
  "${DECAPOD_COMMIT}" \
  "${EXPECTED_PINCHER_VERSION}" \
  "${EXPECTED_AMNION_VERSION}" \
  "${EXPECTED_DECAPOD_VERSION}" <<'PY'
import json
import re
import sys

(
    pincher_ver,
    pincher_sha,
    pincher_emb_decapod,
    amnion_ver,
    amnion_sha,
    decapod_ver,
    decapod_sha,
    exp_pincher,
    exp_amnion,
    exp_decapod,
) = sys.argv[1:11]

SEMVER_RE = re.compile(r"^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.+-]+)?$")
SHA40_RE = re.compile(r"^[0-9a-f]{40}$")
FORBIDDEN_REFS = {"", "unknown", "main", "master", "latest", "head", "dev"}

blockers = []

def check_component(name, crate, binary, repo, version, commit, expected_ver, extra=None):
    comp_blockers = []
    if not version or version.lower() in FORBIDDEN_REFS or not SEMVER_RE.match(version):
        comp_blockers.append(
            f"{name}: version '{version}' is not a valid semver release pin"
        )
    if not commit or commit.lower() in FORBIDDEN_REFS or not SHA40_RE.match(commit):
        comp_blockers.append(
            f"{name}: commit '{commit}' must be an explicit 40-char lowercase hex SHA (never 'unknown' or unverified branch ref)"
        )
    if expected_ver and version != expected_ver:
        comp_blockers.append(
            f"{name}: pinned version '{version}' does not match expected release '{expected_ver}'"
        )
    if name == "pincher":
        if not pincher_emb_decapod or not SEMVER_RE.match(pincher_emb_decapod):
            comp_blockers.append(
                f"pincher: embedded_decapod '{pincher_emb_decapod}' is not a valid semver release pin"
            )
    blockers.extend(comp_blockers)
    entry = {
        "crate": crate,
        "binary": binary,
        "repo": repo,
        "version": version,
        "commit": commit,
        "status": "blocked" if comp_blockers else "ok",
    }
    if expected_ver:
        entry["expected_version"] = expected_ver
    if extra:
        entry.update(extra)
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
        extra={"embedded_decapod": pincher_emb_decapod},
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
    ),
}

blocked = len(blockers) > 0
payload = {
    "schema_version": "darkmatter.runtime_freshness.v1",
    "status": "blocked" if blocked else "ok",
    "blocked": blocked,
    "components": components,
    "blockers": blockers,
}
print(json.dumps(payload, indent=2))
sys.exit(2 if blocked else 0)
PY
