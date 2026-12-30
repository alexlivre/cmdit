#!/usr/bin/env bash
# cmdit installer — Linux and macOS (installs cmdit + OpenTUI native runtime)
set -euo pipefail

REPO="alexlivre/cmdit"
VERSION="${VERSION:-latest}"
OPENTUI_VERSION="${OPENTUI_VERSION:-v0.9.19}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$ARCH" in
    x86_64)  GOARCH="amd64"; OTARCH="x64" ;;
    aarch64|arm64) GOARCH="arm64"; OTARCH="arm64" ;;
    *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

case "$OS" in
    linux)  BINARY="cmdit-linux-$GOARCH"; LIBNAME="libopentui.so" ;;
    darwin) BINARY="cmdit-darwin-$GOARCH"; LIBNAME="libopentui.dylib" ;;
    *) echo "Unsupported OS: $OS" >&2; exit 1 ;;
esac

if [ "$VERSION" = "latest" ]; then
    URL="https://github.com/$REPO/releases/latest/download/$BINARY"
else
    URL="https://github.com/$REPO/releases/download/$VERSION/$BINARY"
fi

echo "→ Installing cmdit for $OS/$GOARCH..."
TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT
curl -sSL "$URL" -o "$TMP"
chmod +x "$TMP"

INSTALL_DIR="/usr/local/bin"
if [ -w "$INSTALL_DIR" ]; then
    mv "$TMP" "$INSTALL_DIR/cmdit"
else
    sudo mv "$TMP" "$INSTALL_DIR/cmdit"
fi

# Install OpenTUI native runtime library
OT_URL="https://github.com/anomalyco/opentui/releases/download/${OPENTUI_VERSION}/opentui-native-${OPENTUI_VERSION}-${OS}-${OTARCH}.zip"
LIB_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/cmdit/lib"
mkdir -p "$LIB_DIR"
OT_TMP="$(mktemp --suffix=.zip)"
echo "→ Installing OpenTUI ${OPENTUI_VERSION} runtime ($LIBNAME)..."
curl -sSL "$OT_URL" -o "$OT_TMP"
unzip -qo -j "$OT_TMP" "$LIBNAME" -d "$LIB_DIR"
rm -f "$OT_TMP"

echo "✅ cmdit installed to $INSTALL_DIR/cmdit"
echo "   OpenTUI runtime installed to $LIB_DIR/$LIBNAME"
echo "   Run: cmdit --check-runtime"
