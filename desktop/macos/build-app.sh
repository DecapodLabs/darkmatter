#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
MACOS_DIR="${ROOT_DIR}/desktop/macos"
VERSION="${DARKMATTER_VERSION:-5.2.0}"
BUILD_NUMBER=""
OUT_APP=""
CODESIGN_IDENTITY="${DARKMATTER_CODESIGN_IDENTITY:--}"

usage() {
  cat <<EOF
Usage: $0 [options]
  --version <ver>        CFBundleShortVersionString (default: ${VERSION})
  --build-number <num>   CFBundleVersion numeric build string (default: derived from version)
  --out <path>           Output path for Darkmatter.app bundle (required)
  --sign <identity>      codesign identity (default: ad-hoc '-')
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --build-number) BUILD_NUMBER="$2"; shift 2 ;;
    --out) OUT_APP="$2"; shift 2 ;;
    --sign) CODESIGN_IDENTITY="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
done

if [[ -z "${OUT_APP}" ]]; then
  echo "error: --out <path/to/Darkmatter.app> is required" >&2
  exit 2
fi

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "error: desktop/macos/build-app.sh requires macOS (Darwin) with swiftc" >&2
  exit 1
fi

if ! command -v swiftc >/dev/null 2>&1; then
  echo "error: swiftc not found in PATH" >&2
  exit 1
fi

if [[ -z "${BUILD_NUMBER}" ]]; then
  BUILD_NUMBER="$(printf '%s' "${VERSION}" | sed -E 's/[^0-9.]//g')"
  if [[ -z "${BUILD_NUMBER}" ]]; then
    BUILD_NUMBER="520"
  fi
fi

rm -rf "${OUT_APP}"
mkdir -p "${OUT_APP}/Contents/MacOS" "${OUT_APP}/Contents/Resources"

cp "${MACOS_DIR}/Info.plist" "${OUT_APP}/Contents/Info.plist"

python3 - "${OUT_APP}/Contents/Info.plist" "${VERSION}" "${BUILD_NUMBER}" <<'PY'
import plistlib
import sys
from pathlib import Path

plist_path = Path(sys.argv[1])
version = sys.argv[2]
build_number = sys.argv[3]
with plist_path.open("rb") as f:
    data = plistlib.load(f)
data["CFBundleShortVersionString"] = version
data["CFBundleVersion"] = build_number
with plist_path.open("wb") as f:
    plistlib.dump(data, f, fmt=plistlib.FMT_XML, sort_keys=True)
PY

swiftc \
  -O \
  -target arm64-apple-macos14.0 \
  -framework AppKit \
  -framework Foundation \
  -framework WebKit \
  -framework AVFoundation \
  -framework Speech \
  -o "${OUT_APP}/Contents/MacOS/DarkmatterDesktop" \
  "${MACOS_DIR}/DarkmatterApp.swift"

chmod 0755 "${OUT_APP}/Contents/MacOS/DarkmatterDesktop"

if command -v codesign >/dev/null 2>&1; then
  codesign --force --deep --sign "${CODESIGN_IDENTITY}" "${OUT_APP}"
  codesign --verify --deep --strict "${OUT_APP}"
fi

echo "Built ${OUT_APP} (version=${VERSION}, build=${BUILD_NUMBER})"
