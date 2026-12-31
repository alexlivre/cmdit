#!/usr/bin/env bash
# Build, install (--user), and export a single-file Flatpak bundle for cmdit.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
APP_ID="io.github.alexlivre.cmdit"
MANIFEST="${SCRIPT_DIR}/${APP_ID}.yml"
BUILD_DIR="${SCRIPT_DIR}/build-dir"
STATE_DIR="${SCRIPT_DIR}/.flatpak-builder"
OSTREE_REPO="${SCRIPT_DIR}/repo"
DIST_DIR="${REPO_ROOT}/dist"
BUNDLE_PATH="${DIST_DIR}/${APP_ID}-x86_64.flatpak"

ARCH="$(uname -m)"
if [ "$ARCH" != "x86_64" ]; then
    echo "Unsupported architecture for this prebuilt Flatpak manifest: $ARCH (expected x86_64)" >&2
    exit 1
fi

cd "$REPO_ROOT"

# 1. Build Linux amd64 binary (if Go toolchain is available)
if command -v go >/dev/null 2>&1; then
    echo "→ Building bin/cmdit-linux-amd64..."
    make build-linux
elif [ ! -f "bin/cmdit-linux-amd64" ]; then
    echo "Error: bin/cmdit-linux-amd64 not found and 'go' is not installed." >&2
    exit 1
fi

# 2. Ensure OpenTUI native runtime library is present
if [ ! -f ".opentui-cache/linux-x64/libopentui.so" ]; then
    echo "→ Fetching OpenTUI native runtime..."
    bash scripts/fetch-opentui.sh .opentui-cache
fi

# 3. Validate desktop entry and AppStream metadata (if tools exist)
if command -v desktop-file-validate >/dev/null 2>&1; then
    echo "→ Validating desktop entry..."
    desktop-file-validate "${SCRIPT_DIR}/${APP_ID}.desktop"
fi
if command -v appstreamcli >/dev/null 2>&1; then
    echo "→ Validating AppStream metainfo..."
    appstreamcli validate --no-net "${SCRIPT_DIR}/${APP_ID}.metainfo.xml"
fi

# 4. Select flatpak-builder binary or org.flatpak.Builder Flatpak
if command -v flatpak-builder >/dev/null 2>&1; then
    BUILDER=(flatpak-builder)
elif flatpak info org.flatpak.Builder >/dev/null 2>&1; then
    BUILDER=(flatpak run org.flatpak.Builder)
else
    echo "Error: neither 'flatpak-builder' nor 'org.flatpak.Builder' is installed." >&2
    exit 1
fi

echo "→ Building & installing ${APP_ID} (user)..."
"${BUILDER[@]}" \
    --user \
    --install \
    --force-clean \
    --disable-rofiles-fuse \
    --state-dir="${STATE_DIR}" \
    --repo="${OSTREE_REPO}" \
    "${BUILD_DIR}" \
    "${MANIFEST}"

# 5. Export single-file bundle
mkdir -p "${DIST_DIR}"
echo "→ Exporting bundle to ${BUNDLE_PATH}..."
flatpak build-bundle "${OSTREE_REPO}" "${BUNDLE_PATH}" "${APP_ID}"

echo "✅ Flatpak packaged and installed!"
echo "   Run:    flatpak run ${APP_ID}"
echo "   Check:  flatpak run ${APP_ID} --check-runtime"
echo "   Bundle: ${BUNDLE_PATH}"
