#!/usr/bin/env bash
# Download the pinned OpenTUI native shared library for cmdit (Linux / macOS).
set -euo pipefail

OPENTUI_VERSION="${OPENTUI_VERSION:-v0.9.19}"
OUT_ROOT="${1:-.opentui-cache}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64)  ARCH="x64" ;;
  aarch64) ARCH="arm64" ;;
  arm64)   ARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

case "$OS" in
  linux|darwin) SLUG="${OS}-${ARCH}" ;;
  *) echo "Unsupported OS: $OS" >&2; exit 1 ;;
esac

ARCHIVE="opentui-native-${OPENTUI_VERSION}-${SLUG}.zip"
URL="https://github.com/anomalyco/opentui/releases/download/${OPENTUI_VERSION}/${ARCHIVE}"
DEST="${OUT_ROOT}/${SLUG}"

mkdir -p "$DEST"
TMP_ZIP="$(mktemp --suffix=.zip)"
trap 'rm -f "$TMP_ZIP"' EXIT

echo "→ Downloading OpenTUI ${OPENTUI_VERSION} (${SLUG})..."
curl -sSL "$URL" -o "$TMP_ZIP"
unzip -qo "$TMP_ZIP" -d "$DEST"
echo "✅ Installed OpenTUI native runtime in ${DEST}"
