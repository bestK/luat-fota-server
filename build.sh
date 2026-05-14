#!/usr/bin/env bash
set -euo pipefail

TARGET_OS="${TARGET_OS:-linux}"
TARGET_ARCH="${TARGET_ARCH:-amd64}"
SKIP_INSTALL="${SKIP_INSTALL:-0}"
SKIP_TEST="${SKIP_TEST:-0}"
UPX="${UPX:-1}"

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ADMIN_DIR="$ROOT_DIR/admin"
DIST_DIR="$ROOT_DIR/dist"
OUTPUT_NAME="fota-server-${TARGET_OS}-${TARGET_ARCH}"
if [[ "$TARGET_OS" == "windows" ]]; then
    OUTPUT_NAME+=".exe"
fi
OUTPUT_PATH="$DIST_DIR/$OUTPUT_NAME"

require_command() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "command not found: $1" >&2
        exit 1
    fi
}

require_command pnpm
require_command go
if [[ "$UPX" == "1" ]]; then
    require_command upx
fi

if [[ "$SKIP_TEST" != "1" ]]; then
    echo "==> Run Go tests"
    pushd "$ROOT_DIR" >/dev/null
    go test ./...
    popd >/dev/null
fi

echo "==> Build fota-server admin panel"
pushd "$ADMIN_DIR" >/dev/null
if [[ "$SKIP_INSTALL" != "1" ]]; then
    pnpm install --frozen-lockfile
fi
pnpm run build
popd >/dev/null

echo "==> Build fota-server binary ($TARGET_OS/$TARGET_ARCH)"
mkdir -p "$DIST_DIR"
pushd "$ROOT_DIR" >/dev/null
CGO_ENABLED=0 GOOS="$TARGET_OS" GOARCH="$TARGET_ARCH" go build -trimpath -ldflags='-s -w' -o "$OUTPUT_PATH" .
if [[ "$UPX" == "1" ]]; then
    echo "==> Compress with UPX: $OUTPUT_PATH"
    upx --best --lzma "$OUTPUT_PATH"
fi
popd >/dev/null

echo "==> Build complete: $OUTPUT_PATH"