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
}

PINCHER_BIN="${PINCHER_BIN:-}"
AMNION_BIN="${AMNION_BIN:-}"
DECAPOD_BIN="${DECAPOD_BIN:-}"

PINCHER_VERSION="${PINCHER_VERSION:-0.4.0}"
PINCHER_COMMIT="${PINCHER_COMMIT:-5849a33acef4c0bf02dc1f10c3292879abc6395e}"
PINCHER_EMBEDDED_DECAPOD_VERSION="${PINCHER_EMBEDDED_DECAPOD_VERSION:-0.185.0}"
AMNION_VERSION="${AMNION_VERSION:-0.4.0}"
AMNION_COMMIT="${AMNION_COMMIT:-bf675d07d78d34e8ad1c79ef4891d43dd785775d}"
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
ARCHIVE_TEMP="$(mktemp "${OUT_DIR}/.darkmatter-archive.XXXXXX")"
python3 - "${BUILD_EPOCH}" "${STAGE_DIR}" "${ARCHIVE_TEMP}" <<'PY'
import gzip
from pathlib import Path
import sys
import tarfile

epoch, stage, output = int(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3])
with output.open("wb") as raw:
    with gzip.GzipFile(filename="", fileobj=raw, mode="wb", mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w", format=tarfile.USTAR_FORMAT) as archive:
            for name, mode in (("darkmatter", 0o755), ("THIRD_PARTY_NOTICES.md", 0o644)):
                with (stage / name).open("rb") as entry:
                    info = tarfile.TarInfo(name)
                    info.size = (stage / name).stat().st_size
                    info.mode = mode
                    info.mtime = epoch
                    archive.addfile(info, entry)
PY
chmod 0644 "${ARCHIVE_TEMP}"
mv "${ARCHIVE_TEMP}" "${ARCHIVE_PATH}"
ARCHIVE_TEMP=""

ARCHIVE_SHA="$(sha256_file "${ARCHIVE_PATH}")"
SUMS_FILE="${OUT_DIR}/SHA256SUMS"
if [[ -f "${SUMS_FILE}" ]]; then
  grep -v "  ${ARCHIVE_NAME}\$" "${SUMS_FILE}" > "${SUMS_FILE}.tmp" || true
  mv "${SUMS_FILE}.tmp" "${SUMS_FILE}"
fi
printf '%s  %s\n' "${ARCHIVE_SHA}" "${ARCHIVE_NAME}" >> "${SUMS_FILE}"

echo "Release artifact ready:"
echo "  Archive: ${ARCHIVE_PATH}"
echo "  SHA256:  ${ARCHIVE_SHA}"
echo "  Bundle:  pincher=${PINCHER_VERSION} (${PINCHER_SHA:0:12}) amnion=${AMNION_VERSION} (${AMNION_SHA:0:12}) decapod=${DECAPOD_VERSION} (${DECAPOD_SHA:0:12})"
