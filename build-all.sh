#!/usr/bin/env bash
set -euo pipefail

APP_NAME="pww_encrypt"
BUILD_DIR="build"

GREEN='\033[0;32m'
CYAN='\033[0;36m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

log()  { echo -e "${GREEN}[BUILD]${NC} $*"; }
info() { echo -e "${CYAN}[INFO]${NC}  $*"; }
warn() { echo -e "${YELLOW}[WARN]${NC}  $*"; }
err()  { echo -e "${RED}[ERR]${NC}   $*"; }

mkdir -p "$BUILD_DIR"

# GOOS / GOARCH / CC / EXTRA_LDFLAGS
TARGETS=(
    "darwin:arm64:cc:"
    "darwin:amd64:cc:"
    "linux:amd64:x86_64-linux-musl-gcc:"
    "windows:amd64:x86_64-w64-mingw32-gcc:-H=windowsgui"
)

SUCCESS=()
FAILED=()

for target in "${TARGETS[@]}"; do
    IFS=":" read -r GOOS GOARCH CC LDFLAGS_EXTRA <<< "$target"

    if [[ "$CC" != "cc" ]]; then
        if ! command -v "$CC" &>/dev/null; then
            warn "跳过 ${GOOS}/${GOARCH} (缺少交叉编译器: ${CC})"
            FAILED+=("${GOOS}/${GOARCH} (缺少 ${CC})")
            continue
        fi
    fi

    OUTPUT="${BUILD_DIR}/${APP_NAME}-${GOOS}-${GOARCH}"
    [[ "$GOOS" == "windows" ]] && OUTPUT="${OUTPUT}.exe"

    LDFLAGS="-s -w"
    [[ -n "$LDFLAGS_EXTRA" ]] && LDFLAGS="${LDFLAGS} ${LDFLAGS_EXTRA}"

    log "编译 ${GOOS}/${GOARCH} → ${OUTPUT}"

    if CGO_ENABLED=1 GOOS="$GOOS" GOARCH="$GOARCH" CC="$CC" \
        go build -ldflags="${LDFLAGS}" -o "$OUTPUT" . 2>&1; then
        SUCCESS+=("${GOOS}/${GOARCH}:${OUTPUT}")
    else
        FAILED+=("${GOOS}/${GOARCH} (编译失败)")
    fi
done

echo ""
echo "=============================="
echo "  构建结果汇总"
echo "=============================="
if [[ ${#SUCCESS[@]} -gt 0 ]]; then
    log "成功:"
    for s in "${SUCCESS[@]}"; do
        info "  ${s##*:}"
    done
fi
if [[ ${#FAILED[@]} -gt 0 ]]; then
    err "失败/跳过:"
    for f in "${FAILED[@]}"; do
        warn "  $f"
    done
fi
echo ""
info "输出目录: ${BUILD_DIR}/"
ls -lh "$BUILD_DIR"/${APP_NAME}-* 2>/dev/null || true
