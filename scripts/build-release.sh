#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PAYLOAD_DIR="${ROOT_DIR}/internal/bundle/payload"

VERSION="${DARKMATTER_VERSION:-5.2.0}"
TARGET_OS="${TARGET_OS:-$(go env GOOS)}"
TARGET_ARCH="${TARGET_ARCH:-$(go env GOARCH)}"
OUT_DIR="${OUT_DIR:-${ROOT_DIR}/dist}"

verify_release_notices() {
  if [[ ! -f "${ROOT_DIR}/THIRD_PARTY_NOTICES.md" ]]; then
    echo "error: THIRD_PARTY_NOTICES.md is required for release packaging" >&2
    exit 1
  fi
  if [[ ! -f "${ROOT_DIR}/LICENSE" ]]; then
    echo "error: LICENSE is required for release packaging" >&2
    exit 1
  fi
}

MACOS_APP_PATH="${MACOS_APP_PATH:-}"
SKIP_MACOS_APP_BUILD="${SKIP_MACOS_APP_BUILD:-0}"

PINCHER_BIN="${PINCHER_BIN:-}"
AMNION_BIN="${AMNION_BIN:-}"
DECAPOD_BIN="${DECAPOD_BIN:-}"

PINCHER_VERSION="${PINCHER_VERSION:-0.5.0}"
PINCHER_COMMIT="${PINCHER_COMMIT:-f3ca0e3479a1492189364f5e26f2d8d30a8e23b0}"
PINCHER_EMBEDDED_DECAPOD_VERSION="${PINCHER_EMBEDDED_DECAPOD_VERSION:-0.185.0}"
AMNION_VERSION="${AMNION_VERSION:-0.4.1}"
AMNION_COMMIT="${AMNION_COMMIT:-31fe12adf4152125f826808122aa54b341bc3aa4}"
DECAPOD_VERSION="${DECAPOD_VERSION:-0.196.1}"
DECAPOD_COMMIT="${DECAPOD_COMMIT:-dc146e6e68cff77e53594638b972f7365a6f1b33}"
PINCHER_PROTOCOL="${PINCHER_PROTOCOL:-pincher.host.v1}"

BUILD_SIBLINGS=0
KEEP_PAYLOAD=0
CHECK_FRESHNESS_ONLY=0
EXPECTED_PINCHER_VERSION="${EXPECTED_PINCHER_VERSION:-}"
EXPECTED_AMNION_VERSION="${EXPECTED_AMNION_VERSION:-}"
EXPECTED_DECAPOD_VERSION="${EXPECTED_DECAPOD_VERSION:-}"

usage() {
  cat <<EOF
Usage: $0 [options]
  --version <ver>            Darkmatter release version (default: ${VERSION})
  --os <goos>                Target GOOS: darwin|linux (default: ${TARGET_OS})
  --arch <goarch>            Target GOARCH: arm64|amd64 (default: ${TARGET_ARCH})
  --pincher-bin <path>       Path to pinned pincher binary for target OS/arch
  --amnion-bin <path>        Path to pinned amnion binary for target OS/arch
  --decapod-bin <path>       Path to pinned decapod binary for target OS/arch
  --pincher-version <ver>    Pinned pincher version (default: ${PINCHER_VERSION})
  --pincher-commit <sha>     Pinned pincher git commit
  --pincher-embedded-decapod-version <ver>
                             Decapod version inside Pincher, if independently known
  --amnion-version <ver>     Pinned amnion version (default: ${AMNION_VERSION})
  --amnion-commit <sha>      Pinned amnion git commit
  --decapod-version <ver>    Pinned decapod version (default: ${DECAPOD_VERSION})
  --decapod-commit <sha>     Pinned decapod git commit
  --check-freshness          Verify pinned runtime versions and 40-char SHAs, then exit
  --expected-pincher-version <ver>
                             Expected pincher release version for freshness check
  --expected-amnion-version <ver>
                             Expected amnion (amnion-ai) release version for freshness check
  --expected-decapod-version <ver>
                             Expected decapod release version for freshness check
  --build-siblings           Build pincher, amnion, and decapod from sibling ../ repos
  --macos-app <path>         Path to prebuilt Darkmatter.app bundle for darwin packaging
  --skip-macos-app-build     Skip building Darkmatter.app on darwin (requires --macos-app or non-darwin target)
  --out-dir <dir>            Output directory (default: ${OUT_DIR})
  --keep-payload             Keep generated internal/bundle/payload after build

SOURCE_DATE_EPOCH overrides the source commit timestamp used for reproducible packaging.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --os) TARGET_OS="$2"; shift 2 ;;
    --arch) TARGET_ARCH="$2"; shift 2 ;;
    --pincher-bin) PINCHER_BIN="$2"; shift 2 ;;
    --amnion-bin) AMNION_BIN="$2"; shift 2 ;;
    --decapod-bin) DECAPOD_BIN="$2"; shift 2 ;;
    --pincher-version) PINCHER_VERSION="$2"; shift 2 ;;
    --pincher-commit) PINCHER_COMMIT="$2"; shift 2 ;;
    --pincher-embedded-decapod-version) PINCHER_EMBEDDED_DECAPOD_VERSION="$2"; shift 2 ;;
    --amnion-version) AMNION_VERSION="$2"; shift 2 ;;
    --amnion-commit) AMNION_COMMIT="$2"; shift 2 ;;
    --decapod-version) DECAPOD_VERSION="$2"; shift 2 ;;
    --decapod-commit) DECAPOD_COMMIT="$2"; shift 2 ;;
    --check-freshness) CHECK_FRESHNESS_ONLY=1; shift ;;
    --expected-pincher-version) EXPECTED_PINCHER_VERSION="$2"; shift 2 ;;
    --expected-amnion-version) EXPECTED_AMNION_VERSION="$2"; shift 2 ;;
    --expected-decapod-version) EXPECTED_DECAPOD_VERSION="$2"; shift 2 ;;
    --build-siblings) BUILD_SIBLINGS=1; shift ;;
    --macos-app) MACOS_APP_PATH="$2"; shift 2 ;;
    --skip-macos-app-build) SKIP_MACOS_APP_BUILD=1; shift ;;
    --out-dir) OUT_DIR="$2"; shift 2 ;;
    --keep-payload) KEEP_PAYLOAD=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
done

run_freshness_check() {
  local args=(
    --pincher-version "${PINCHER_VERSION}"
    --pincher-commit "${PINCHER_COMMIT}"
    --pincher-embedded-decapod-version "${PINCHER_EMBEDDED_DECAPOD_VERSION}"
    --amnion-version "${AMNION_VERSION}"
    --amnion-commit "${AMNION_COMMIT}"
    --decapod-version "${DECAPOD_VERSION}"
    --decapod-commit "${DECAPOD_COMMIT}"
  )
  if [[ -n "${EXPECTED_PINCHER_VERSION}" ]]; then
    args+=(--expected-pincher-version "${EXPECTED_PINCHER_VERSION}")
  fi
  if [[ -n "${EXPECTED_AMNION_VERSION}" ]]; then
    args+=(--expected-amnion-version "${EXPECTED_AMNION_VERSION}")
  fi
  if [[ -n "${EXPECTED_DECAPOD_VERSION}" ]]; then
    args+=(--expected-decapod-version "${EXPECTED_DECAPOD_VERSION}")
  fi
  bash "${ROOT_DIR}/scripts/check-runtime-freshness.sh" "${args[@]}"
}

if [[ "${CHECK_FRESHNESS_ONLY}" -eq 1 ]]; then
  run_freshness_check
  exit $?
fi

BUILD_EPOCH="${SOURCE_DATE_EPOCH:-$(git -C "${ROOT_DIR}" log -1 --format=%ct)}"
if [[ ! "${BUILD_EPOCH}" =~ ^[0-9]+$ ]]; then
  echo "error: SOURCE_DATE_EPOCH must be a non-negative Unix timestamp" >&2
  exit 2
fi
BUILT_AT="$(python3 - "${BUILD_EPOCH}" <<'PY'
from datetime import datetime, timezone
import sys

print(datetime.fromtimestamp(int(sys.argv[1]), timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"))
PY
)"

PINCHER_KERNEL_FIELD=""
if [[ -n "${PINCHER_EMBEDDED_DECAPOD_VERSION}" ]]; then
  if [[ ! "${PINCHER_EMBEDDED_DECAPOD_VERSION}" =~ ^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.+-]+)?$ ]]; then
    echo "error: invalid Pincher embedded Decapod version" >&2
    exit 2
  fi
  PINCHER_KERNEL_FIELD="$(printf ',\n      "embedded_decapod": "%s"' "${PINCHER_EMBEDDED_DECAPOD_VERSION}")"
fi

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

if [[ "${BUILD_SIBLINGS}" -eq 1 ]]; then
  PARENT_DIR="$(cd "${ROOT_DIR}/.." && pwd)"
  for repo in decapod pincher amnion; do
    if [[ ! -d "${PARENT_DIR}/${repo}" ]]; then
      echo "error: --build-siblings requires sibling directory ${PARENT_DIR}/${repo}" >&2
      exit 1
    fi
  done
  (cd "${PARENT_DIR}/decapod" && cargo build --release)
  (cd "${PARENT_DIR}/pincher" && cargo build --release)
  (cd "${PARENT_DIR}/amnion" && cargo build --release)
  DECAPOD_BIN="${PARENT_DIR}/decapod/target/release/decapod"
  PINCHER_BIN="${PARENT_DIR}/pincher/target/release/pincher"
  AMNION_BIN="${PARENT_DIR}/amnion/target/release/amnion"
  DECAPOD_COMMIT="$(git -C "${PARENT_DIR}/decapod" rev-parse HEAD 2>/dev/null || echo unknown)"
  PINCHER_COMMIT="$(git -C "${PARENT_DIR}/pincher" rev-parse HEAD 2>/dev/null || echo unknown)"
  AMNION_COMMIT="$(git -C "${PARENT_DIR}/amnion" rev-parse HEAD 2>/dev/null || echo unknown)"
fi

run_freshness_check >/dev/null

for pair in "pincher:${PINCHER_BIN}" "amnion:${AMNION_BIN}" "decapod:${DECAPOD_BIN}"; do
  name="${pair%%:*}"
  bin="${pair#*:}"
  if [[ -z "${bin}" || ! -f "${bin}" ]]; then
    echo "error: missing ${name} binary (pass --${name}-bin <path> or --build-siblings)" >&2
    exit 1
  fi
done

cleanup() {
  if [[ "${KEEP_PAYLOAD}" -eq 0 ]]; then
    rm -rf "${PAYLOAD_DIR}"
  fi
  if [[ -n "${STAGE_DIR:-}" && -d "${STAGE_DIR}" ]]; then
    rm -rf "${STAGE_DIR}"
  fi
  if [[ -n "${ARCHIVE_TEMP:-}" ]]; then
    rm -f "${ARCHIVE_TEMP}"
  fi
}
trap cleanup EXIT

verify_release_notices
rm -rf "${PAYLOAD_DIR}"
mkdir -p "${PAYLOAD_DIR}" "${OUT_DIR}"

PINCHER_SHA="$(sha256_file "${PINCHER_BIN}")"
AMNION_SHA="$(sha256_file "${AMNION_BIN}")"
DECAPOD_SHA="$(sha256_file "${DECAPOD_BIN}")"

gzip -9 -n -c "${PINCHER_BIN}" > "${PAYLOAD_DIR}/pincher.gz"
gzip -9 -n -c "${AMNION_BIN}"  > "${PAYLOAD_DIR}/amnion.gz"
gzip -9 -n -c "${DECAPOD_BIN}" > "${PAYLOAD_DIR}/decapod.gz"
cp "${ROOT_DIR}/THIRD_PARTY_NOTICES.md" "${PAYLOAD_DIR}/THIRD_PARTY_NOTICES.md"

cat > "${PAYLOAD_DIR}/manifest.json" <<EOF
{
  "schema_version": "darkmatter.bundle.v1",
  "darkmatter_version": "${VERSION}",
  "target_os": "${TARGET_OS}",
  "target_arch": "${TARGET_ARCH}",
  "built_at": "${BUILT_AT}",
  "components": {
    "pincher": {
      "version": "${PINCHER_VERSION}",
      "commit": "${PINCHER_COMMIT}",
      "sha256": "${PINCHER_SHA}",
      "license": "MIT",
      "protocol": "${PINCHER_PROTOCOL}"${PINCHER_KERNEL_FIELD}
    },
    "amnion": {
      "version": "${AMNION_VERSION}",
      "commit": "${AMNION_COMMIT}",
      "sha256": "${AMNION_SHA}",
      "license": "MIT"
    },
    "decapod": {
      "version": "${DECAPOD_VERSION}",
      "commit": "${DECAPOD_COMMIT}",
      "sha256": "${DECAPOD_SHA}",
      "license": "MIT"
    }
  }
}
EOF

STAGE_DIR="$(mktemp -d)"
ARCHIVE_NAME="darkmatter_${VERSION}_${TARGET_OS}_${TARGET_ARCH}.tar.gz"
ARCHIVE_PATH="${OUT_DIR}/${ARCHIVE_NAME}"

echo "Building Darkmatter ${VERSION} (${TARGET_OS}/${TARGET_ARCH}) with bundled_runtime..."
(
  cd "${ROOT_DIR}"
  CGO_ENABLED=0 GOOS="${TARGET_OS}" GOARCH="${TARGET_ARCH}" \
    go build -trimpath -tags bundled_runtime \
    -ldflags "-s -w -X main.Version=${VERSION}" \
    -o "${STAGE_DIR}/darkmatter" \
    ./cmd/darkmatter
)

cp "${ROOT_DIR}/THIRD_PARTY_NOTICES.md" "${STAGE_DIR}/THIRD_PARTY_NOTICES.md"
cp "${ROOT_DIR}/LICENSE" "${STAGE_DIR}/LICENSE"

INCLUDE_MACOS_APP=0
if [[ "${TARGET_OS}" == "darwin" ]]; then
  if [[ -n "${MACOS_APP_PATH}" ]]; then
    if [[ ! -d "${MACOS_APP_PATH}" || ! -x "${MACOS_APP_PATH}/Contents/MacOS/DarkmatterDesktop" ]]; then
      echo "error: --macos-app must point to a valid Darkmatter.app bundle containing Contents/MacOS/DarkmatterDesktop" >&2
      exit 1
    fi
    cp -R "${MACOS_APP_PATH}" "${STAGE_DIR}/Darkmatter.app"
    INCLUDE_MACOS_APP=1
  elif [[ "${SKIP_MACOS_APP_BUILD}" -eq 0 ]]; then
    if [[ "$(uname -s)" != "Darwin" ]]; then
      echo "error: darwin release packaging requires --macos-app <path> when building off macOS" >&2
      exit 1
    fi
    bash "${ROOT_DIR}/desktop/macos/build-app.sh" \
      --version "${VERSION}" \
      --out "${STAGE_DIR}/Darkmatter.app"
    INCLUDE_MACOS_APP=1
  else
    echo "error: darwin release packaging requires Darkmatter.app for Homebrew parity (provide --macos-app or omit --skip-macos-app-build)" >&2
    exit 1
  fi
fi

ARCHIVE_TEMP="$(mktemp "${OUT_DIR}/.darkmatter-archive.XXXXXX")"
python3 - "${BUILD_EPOCH}" "${STAGE_DIR}" "${ARCHIVE_TEMP}" "${INCLUDE_MACOS_APP}" <<'PY'
import gzip
from pathlib import Path
import stat
import sys
import tarfile

epoch = int(sys.argv[1])
stage = Path(sys.argv[2])
output = Path(sys.argv[3])
include_app = sys.argv[4] == "1"

def add_file(archive, src, arcname, mode):
    with src.open("rb") as entry:
        info = tarfile.TarInfo(arcname)
        info.size = src.stat().st_size
        info.mode = mode
        info.mtime = epoch
        info.uid = 0
        info.gid = 0
        info.uname = ""
        info.gname = ""
        archive.addfile(info, entry)

def add_tree(archive, root, prefix):
    dir_info = tarfile.TarInfo(prefix)
    dir_info.type = tarfile.DIRTYPE
    dir_info.mode = 0o755
    dir_info.mtime = epoch
    dir_info.uid = 0
    dir_info.gid = 0
    dir_info.uname = ""
    dir_info.gname = ""
    archive.addfile(dir_info)
    for item in sorted(root.rglob("*")):
        rel = item.relative_to(root).as_posix()
        arcname = f"{prefix}/{rel}"
        st = item.lstat()
        if stat.S_ISDIR(st.st_mode):
            info = tarfile.TarInfo(arcname)
            info.type = tarfile.DIRTYPE
            info.mode = 0o755
            info.mtime = epoch
            info.uid = 0
            info.gid = 0
            info.uname = ""
            info.gname = ""
            archive.addfile(info)
        elif stat.S_ISLNK(st.st_mode):
            info = tarfile.TarInfo(arcname)
            info.type = tarfile.SYMTYPE
            info.linkname = item.readlink().as_posix()
            info.mode = 0o777
            info.mtime = epoch
            info.uid = 0
            info.gid = 0
            info.uname = ""
            info.gname = ""
            archive.addfile(info)
        elif stat.S_ISREG(st.st_mode):
            mode = 0o755 if (st.st_mode & 0o111) else 0o644
            add_file(archive, item, arcname, mode)

with output.open("wb") as raw:
    with gzip.GzipFile(filename="", fileobj=raw, mode="wb", mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w", format=tarfile.USTAR_FORMAT) as archive:
            add_file(archive, stage / "darkmatter", "darkmatter", 0o755)
            add_file(archive, stage / "THIRD_PARTY_NOTICES.md", "THIRD_PARTY_NOTICES.md", 0o644)
            add_file(archive, stage / "LICENSE", "LICENSE", 0o644)
            if include_app:
                add_tree(archive, stage / "Darkmatter.app", "Darkmatter.app")
PY
chmod 0644 "${ARCHIVE_TEMP}"
mv "${ARCHIVE_TEMP}" "${ARCHIVE_PATH}"
ARCHIVE_TEMP=""

verify_archive_parity() {
  local entries
  entries="$(tar -tzf "${ARCHIVE_PATH}")"
  for required in "darkmatter" "THIRD_PARTY_NOTICES.md" "LICENSE"; do
    if ! printf '%s\n' "${entries}" | grep -qx "${required}"; then
      echo "error: release archive missing required entry '${required}'" >&2
      exit 1
    fi
  done
  if [[ "${INCLUDE_MACOS_APP}" -eq 1 ]]; then
    for required in \
      "Darkmatter.app/Contents/Info.plist" \
      "Darkmatter.app/Contents/MacOS/DarkmatterDesktop"; do
      if ! printf '%s\n' "${entries}" | grep -qx "${required}"; then
        echo "error: darwin release archive missing required Homebrew parity entry '${required}'" >&2
        exit 1
      fi
    done
  fi
}

verify_archive_parity

ARCHIVE_SHA="$(sha256_file "${ARCHIVE_PATH}")"
SUMS_FILE="${OUT_DIR}/SHA256SUMS"
if [[ -f "${SUMS_FILE}" ]]; then
  grep -v "  ${ARCHIVE_NAME}\$" "${SUMS_FILE}" > "${SUMS_FILE}.tmp" || true
  mv "${SUMS_FILE}.tmp" "${SUMS_FILE}"
fi
printf '%s  %s\n' "${ARCHIVE_SHA}" "${ARCHIVE_NAME}" >> "${SUMS_FILE}"

RELEASE_MANIFEST="${OUT_DIR}/release-manifest.json"
python3 - "${RELEASE_MANIFEST}" "${VERSION}" "${TARGET_OS}" "${TARGET_ARCH}" "${BUILT_AT}" "${ARCHIVE_NAME}" "${ARCHIVE_SHA}" "${ARCHIVE_PATH}" "${INCLUDE_MACOS_APP}" "${PINCHER_VERSION}" "${PINCHER_COMMIT}" "${PINCHER_SHA}" "${PINCHER_PROTOCOL}" "${PINCHER_EMBEDDED_DECAPOD_VERSION}" "${AMNION_VERSION}" "${AMNION_COMMIT}" "${AMNION_SHA}" "${DECAPOD_VERSION}" "${DECAPOD_COMMIT}" "${DECAPOD_SHA}" <<'PY'
import json
import sys
import tarfile
from pathlib import Path

(
    manifest_path, version, target_os, target_arch, built_at,
    archive_name, archive_sha, archive_path, include_app,
    pincher_ver, pincher_commit, pincher_sha, pincher_proto, pincher_decapod,
    amnion_ver, amnion_commit, amnion_sha,
    decapod_ver, decapod_commit, decapod_sha,
) = sys.argv[1:21]

with tarfile.open(archive_path, "r:gz") as tf:
    members = sorted(m.name for m in tf.getmembers())

doc = {
    "schema_version": "darkmatter.release.v1",
    "version": version,
    "target_os": target_os,
    "target_arch": target_arch,
    "built_at": built_at,
    "archive": {
        "filename": archive_name,
        "sha256": archive_sha,
        "homebrew_parity_verified": include_app == "1" if target_os == "darwin" else False,
        "includes_macos_app": include_app == "1",
        "includes_license": "LICENSE" in members,
        "includes_third_party_notices": "THIRD_PARTY_NOTICES.md" in members,
        "entry_count": len(members),
    },
    "components": {
        "pincher": {
            "version": pincher_ver,
            "commit": pincher_commit,
            "sha256": pincher_sha,
            "protocol": pincher_proto,
            "embedded_decapod": pincher_decapod,
        },
        "amnion": {
            "version": amnion_ver,
            "commit": amnion_commit,
            "sha256": amnion_sha,
        },
        "decapod": {
            "version": decapod_ver,
            "commit": decapod_commit,
            "sha256": decapod_sha,
        },
    },
}
Path(manifest_path).write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")
PY

echo "Release artifact ready:"
echo "  Archive:  ${ARCHIVE_PATH}"
echo "  SHA256:   ${ARCHIVE_SHA}"
echo "  Manifest: ${RELEASE_MANIFEST}"
echo "  Bundle:   pincher=${PINCHER_VERSION} (${PINCHER_SHA:0:12}) amnion=${AMNION_VERSION} (${AMNION_SHA:0:12}) decapod=${DECAPOD_VERSION} (${DECAPOD_SHA:0:12})"
