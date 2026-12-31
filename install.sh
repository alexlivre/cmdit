#!/usr/bin/env bash
# cmdit installer — Linux and macOS (installs cmdit + OpenTUI native runtime)
set -euo pipefail

REPO="alexlivre/cmdit"
VERSION="${VERSION:-latest}"
OPENTUI_VERSION="${OPENTUI_VERSION:-v0.9.19}"

for cmd in curl unzip; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        echo "Error: required command '$cmd' not found. Please install it and retry." >&2
        exit 1
    fi
done

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$ARCH" in
    x86_64)        GOARCH="amd64"; OTARCH="x64" ;;
    aarch64|arm64) GOARCH="arm64"; OTARCH="arm64" ;;
    *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

case "$OS" in
    linux)  BINARY="cmdit-linux-$GOARCH"; LIBNAME="libopentui.so" ;;
    darwin) BINARY="cmdit-darwin-$GOARCH"; LIBNAME="libopentui.dylib" ;;
    *) echo "Unsupported OS: $OS" >&2; exit 1 ;;
esac

if [ "$VERSION" = "latest" ]; then
    BASE_URL="https://github.com/$REPO/releases/latest/download"
else
    BASE_URL="https://github.com/$REPO/releases/download/$VERSION"
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

BIN_TMP="${TMP_DIR}/${BINARY}"
CHECKSUMS_TMP="${TMP_DIR}/checksums.txt"

echo "→ Downloading cmdit (${VERSION}) for ${OS}/${GOARCH}..."
curl -fsSL "${BASE_URL}/${BINARY}" -o "$BIN_TMP"

# Verify SHA-256 checksum when checksums.txt is available in the release.
if curl -fsSL "${BASE_URL}/checksums.txt" -o "$CHECKSUMS_TMP" 2>/dev/null; then
    EXPECTED="$(awk -v file="$BINARY" '$2 == file || $2 == "*"file { print $1; exit }' "$CHECKSUMS_TMP")"
    if [ -n "$EXPECTED" ]; then
        if command -v sha256sum >/dev/null 2>&1; then
            ACTUAL="$(sha256sum "$BIN_TMP" | awk '{print $1}')"
        elif command -v shasum >/dev/null 2>&1; then
            ACTUAL="$(shasum -a 256 "$BIN_TMP" | awk '{print $1}')"
        else
            ACTUAL=""
        fi
        if [ -n "$ACTUAL" ] && [ "$ACTUAL" != "$EXPECTED" ]; then
            echo "Error: SHA-256 mismatch for ${BINARY} (expected ${EXPECTED}, got ${ACTUAL})." >&2
            exit 1
        fi
        if [ -n "$ACTUAL" ]; then
            echo "✓ Checksum verified for ${BINARY}"
        fi
    fi
fi

chmod +x "$BIN_TMP"

# Choose install directory: explicit INSTALL_DIR, else user-local ~/.local/bin (no sudo),
# falling back to /usr/local/bin only when writable.
if [ -n "${INSTALL_DIR:-}" ]; then
    DEST_DIR="$INSTALL_DIR"
elif [ -w "/usr/local/bin" ]; then
    DEST_DIR="/usr/local/bin"
else
    DEST_DIR="${HOME}/.local/bin"
fi

mkdir -p "$DEST_DIR" 2>/dev/null || true
if [ -w "$DEST_DIR" ]; then
    mv -f "$BIN_TMP" "${DEST_DIR}/cmdit"
else
    sudo mv -f "$BIN_TMP" "${DEST_DIR}/cmdit"
fi

# Install matching OpenTUI native runtime library.
OT_URL="https://github.com/anomalyco/opentui/releases/download/${OPENTUI_VERSION}/opentui-native-${OPENTUI_VERSION}-${OS}-${OTARCH}.zip"
LIB_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/cmdit/lib"
OT_TMP="${TMP_DIR}/opentui-native.zip"
mkdir -p "$LIB_DIR"

echo "→ Downloading OpenTUI ${OPENTUI_VERSION} runtime (${LIBNAME})..."
curl -fsSL "$OT_URL" -o "$OT_TMP"
unzip -qo -j "$OT_TMP" "$LIBNAME" -d "$LIB_DIR"

if [ ! -f "${LIB_DIR}/${LIBNAME}" ]; then
    echo "Error: failed to extract ${LIBNAME} from ${OT_URL}." >&2
    exit 1
fi

echo "✅ cmdit installed to ${DEST_DIR}/cmdit"
echo "   OpenTUI runtime installed to ${LIB_DIR}/${LIBNAME}"
case ":${PATH}:" in
    *":${DEST_DIR}:"*) ;;
    *) echo "⚠️  Add ${DEST_DIR} to your PATH: export PATH=\"${DEST_DIR}:\$PATH\"" ;;
esac
echo "   Run: cmdit --check-runtime"
