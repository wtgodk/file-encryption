#!/usr/bin/env bash
set -euo pipefail

APP_NAME="pww-encrypt"
BINARY_NAME="pww_encrypt"
BUILD_DIR="build"

GREEN='\033[0;32m'
CYAN='\033[0;36m'
NC='\033[0m'

log()  { echo -e "${GREEN}[BUILD]${NC} $*"; }
info() { echo -e "${CYAN}[INFO]${NC}  $*"; }

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64)  ARCH="amd64" ;;
    aarch64) ARCH="arm64" ;;
    arm64)   ARCH="arm64" ;;
esac

PLATFORM="${OS}-${ARCH}"
OUTPUT="${BUILD_DIR}/${BINARY_NAME}-${PLATFORM}"

mkdir -p "$BUILD_DIR"

log "编译当前平台: ${PLATFORM}"
CGO_ENABLED=1 go build -ldflags="-s -w" -o "$OUTPUT" .
info "二进制: ${OUTPUT}"

if [[ "$OS" == "darwin" ]]; then
    APP_BUNDLE="${BUILD_DIR}/${APP_NAME}.app"
    CONTENTS="${APP_BUNDLE}/Contents"
    MACOS_DIR="${CONTENTS}/MacOS"

    log "创建 macOS .app 包..."
    rm -rf "$APP_BUNDLE"
    mkdir -p "$MACOS_DIR"

    cp "$OUTPUT" "${MACOS_DIR}/${APP_NAME}"

    cat > "${CONTENTS}/Info.plist" << PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleName</key>
    <string>${APP_NAME}</string>
    <key>CFBundleDisplayName</key>
    <string>PWW File Encryption</string>
    <key>CFBundleIdentifier</key>
    <string>com.pww.file-encryption</string>
    <key>CFBundleVersion</key>
    <string>1.0.0</string>
    <key>CFBundleShortVersionString</key>
    <string>1.0.0</string>
    <key>CFBundleExecutable</key>
    <string>${APP_NAME}</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>LSMinimumSystemVersion</key>
    <string>11.0</string>
    <key>NSHighResolutionCapable</key>
    <true/>
</dict>
</plist>
PLIST

    info ".app 包: ${APP_BUNDLE}"
fi

log "当前平台构建完成 → ${BUILD_DIR}/"
