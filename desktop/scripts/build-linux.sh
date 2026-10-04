#!/usr/bin/env bash
# Builds the Linux bundles (deb, rpm, AppImage) inside the Ubuntu 22.04 image
# from Dockerfile.linux, so they run on Ubuntu 22.04+, Debian 12+, Fedora 36+
# and other distros with glibc 2.35 or newer.
#
# Needs Docker, or Podman with CONTAINER_ENGINE=podman, plus pnpm on the host
# for the web UI. Also leaves the libmpv-linux libraries in place for
# `pnpm tauri dev`.
# Output: desktop/build/linux/target/release/bundle/{deb,rpm,appimage}/
set -euo pipefail

DESKTOP=$(cd "$(dirname "$0")/.." && pwd)
CACHE=$DESKTOP/build/linux

if [ "${1:-}" != --in-container ]; then
    REPO=$(dirname "$DESKTOP")
    IMAGE=velox-desktop-linux-builder
    ENGINE=${CONTAINER_ENGINE:-docker}
    # Rootless Podman already runs container root as the calling user.
    if [ "$ENGINE" = podman ]; then as_user=(); else as_user=(--user "$(id -u):$(id -g)"); fi
    "$ENGINE" build -t "$IMAGE" -f "$DESKTOP/scripts/Dockerfile.linux" "$DESKTOP/scripts"
    # The web UI is plain JS and builds the same on the host.
    (cd "$REPO" && pnpm --filter velox build)
    mkdir -p "$CACHE"
    exec "$ENGINE" run --rm "${as_user[@]}" -v "$REPO:$REPO" -w "$DESKTOP" \
        -e HOME="$CACHE/home" -e CARGO_HOME="$CACHE/cargo" -e CARGO_TARGET_DIR="$CACHE/target" \
        -e APPIMAGE_EXTRACT_AND_RUN=1 \
        "$IMAGE" "$DESKTOP/scripts/build-linux.sh" --in-container
fi

# Inside the container from here on.
LIBS=src-tauri/libmpv-linux
rm -rf "$LIBS"
cp -a /opt/libmpv-linux "$LIBS"

# The system libraries that the shipped ones link against become package
# dependencies, the way dpkg-shlibdeps and rpm's automatic requires work.
mapfile -t system_libs < <(readelf -d "$LIBS"/*.so.* | sed -n 's/.*(NEEDED).*\[\(.*\)\]/\1/p' |
    sort -u | grep -vxF -f <(ls "$LIBS"))
glibc=$(ldd --version | sed -n '1s/.* //p')
deb=() rpm=("libc.so.6(GLIBC_$glibc)(64bit)")
for lib in "${system_libs[@]}"; do
    deb+=("$(dpkg -S "*/x86_64-linux-gnu/$lib" | awk -F: 'NR == 1 { print $1 }')")
    rpm+=("$lib()(64bit)")
done
mapfile -t deb < <(printf '%s\n' "${deb[@]}" | sort -u | sed "s/^libc6\$/libc6 (>= $glibc)/")
json_list() { printf '"%s",' "$@" | sed 's/,$//'; }
config="{\"build\":{\"beforeBuildCommand\":null},\"bundle\":{\"linux\":{
    \"deb\":{\"depends\":[$(json_list "${deb[@]}")]},\"rpm\":{\"depends\":[$(json_list "${rpm[@]}")]}}}}"

node_modules/.bin/tauri build --bundles deb,rpm --config "$config"
# The AppImage takes its libva from next to libmpv (see build-libmpv-linux.sh).
cp /opt/libva-linux/* "$LIBS/"
node_modules/.bin/tauri build --bundles appimage --config "$config"
rm "$LIBS"/libva*

# linuxdeploy also bundles Ubuntu 22.04's libwayland-client, which the newer
# Mesa EGL on the user's system can't work with: WebKit aborts with "Could not
# create default EGL display: EGL_BAD_PARAMETER". Mesa's EGL links
# libwayland-client itself, so the system always has it; repack without it.
APPIMAGES=$CARGO_TARGET_DIR/release/bundle/appimage
rm -f "$APPIMAGES"/*.AppDir/usr/lib/libwayland-client.so.0
OUTPUT=$(echo "$APPIMAGES"/*.AppImage) "$HOME"/.cache/tauri/linuxdeploy-plugin-appimage.AppImage \
    --appdir "$APPIMAGES"/*.AppDir
