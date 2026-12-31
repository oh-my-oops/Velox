#!/usr/bin/env bash
# Cross-compiles the Windows installer (NSIS) on Linux, inside the image from
# Dockerfile.windows; cargo-xwin stands in for the MSVC toolchain.
#
# Needs Docker, or Podman with CONTAINER_ENGINE=podman, plus pnpm on the host
# for the web UI.
# Output: desktop/build/windows/target/x86_64-pc-windows-msvc/release/bundle/nsis/
set -euo pipefail

DESKTOP=$(cd "$(dirname "$0")/.." && pwd)
CACHE=$DESKTOP/build/windows
# shinchiro/mpv-winbuild-cmake deletes its releases after a while, so the archive is kept
# outside the checkout, where CI finds it too. To move to a newer one, change the URL here
# and LIBMPV_SHA256 in Dockerfile.windows.
LIBMPV_URL=https://github.com/shinchiro/mpv-winbuild-cmake/releases/download/20261004/mpv-dev-x86_64-20261004-git-413ff0b1cd.7z
LIBMPV_DIR=$HOME/.cache/velox-desktop-build/$(basename "$LIBMPV_URL" .7z)

if [ "${1:-}" != --in-container ]; then
    REPO=$(dirname "$DESKTOP")
    IMAGE=velox-desktop-windows-builder
    ENGINE=${CONTAINER_ENGINE:-docker}
    # Rootless Podman already runs container root as the calling user.
    if [ "$ENGINE" = podman ]; then as_user=(); else as_user=(--user "$(id -u):$(id -g)"); fi
    if [ ! -f "$LIBMPV_DIR/mpv-dev.7z" ]; then
        mkdir -p "$LIBMPV_DIR"
        curl -fL -o "$LIBMPV_DIR/mpv-dev.7z.part" "$LIBMPV_URL"
        mv "$LIBMPV_DIR/mpv-dev.7z.part" "$LIBMPV_DIR/mpv-dev.7z"
    fi
    "$ENGINE" build -t "$IMAGE" --build-context "libmpv=$LIBMPV_DIR" -f "$DESKTOP/scripts/Dockerfile.windows" "$DESKTOP/scripts"
    # The web UI is plain JS and builds the same on the host.
    (cd "$REPO" && pnpm --filter velox build)
    mkdir -p "$CACHE"
    exec "$ENGINE" run --rm "${as_user[@]}" -v "$REPO:$REPO" -w "$DESKTOP" \
        -e HOME="$CACHE/home" -e CARGO_HOME="$CACHE/cargo" -e CARGO_TARGET_DIR="$CACHE/target" \
        "$IMAGE" "$DESKTOP/scripts/build-windows.sh" --in-container
fi

# Inside the container from here on.
rm -rf src-tauri/libmpv-win
cp -a /opt/libmpv-win src-tauri/libmpv-win
node_modules/.bin/tauri build --runner cargo-xwin --target x86_64-pc-windows-msvc \
    --config '{"build":{"beforeBuildCommand":null}}' --config src-tauri/tauri.windows.conf.json
