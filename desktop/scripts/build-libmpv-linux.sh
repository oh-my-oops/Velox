#!/usr/bin/env bash
# Builds libmpv on top of jellyfin-ffmpeg for the Linux desktop client.
#
# Stock FFmpeg has no `tonemapx`, the CPU filter that reshapes Dolby Vision
# Profile 5 (IPT-PQ-C2) to SDR. jellyfin-ffmpeg adds it as a patch, and the
# macOS build ships the same pairing (see Player::set_dv_reshape).
#
# Runs inside the Ubuntu 22.04 image from Dockerfile.linux (build-linux.sh
# drives it), so the libraries load on any distro with glibc 2.35 or newer.
# Only libmpv, FFmpeg and libplacebo are shipped: libplacebo's file name
# changes with every release, so no distro has the one we link. dav1d and
# libdisplay-info are linked in statically for the same reason. Everything
# else (libass, libva, X11, Wayland, PulseAudio, ...) comes from the system
# and becomes a package dependency.
#
# Output: desktop/src-tauri/libmpv-linux/ for every bundle, plus
# desktop/src-tauri/libva-linux/ for the AppImage. Sources and build trees
# live in desktop/build/libmpv-linux/.
set -euo pipefail

JELLYFIN_FFMPEG_VERSION=8.1.3-1
MPV_VERSION=0.41.0
LIBPLACEBO_VERSION=7.360.1
DAV1D_VERSION=1.5.4
LIBDISPLAY_INFO_VERSION=0.2.0
NV_CODEC_HEADERS_VERSION=13.0.19.0
LIBVA_VERSION=2.24.1
# The oldest release mpv accepts, so it uses as little API as possible beyond
# the libwayland 1.20 that Ubuntu 22.04 runs it with.
WAYLAND_VERSION=1.21.0
WAYLAND_PROTOCOLS_VERSION=1.49
NASM_VERSION=2.16.03

DESKTOP=$(cd "$(dirname "$0")/.." && pwd)
WORK=$DESKTOP/build/libmpv-linux
PREFIX=$WORK/prefix
OUT=$DESKTOP/src-tauri/libmpv-linux
LIBVA_OUT=$DESKTOP/src-tauri/libva-linux
JOBS=$(nproc)

mkdir -p "$WORK" "$PREFIX"
export PATH=$PREFIX/bin:$PATH
export PKG_CONFIG_PATH=$PREFIX/lib/pkgconfig:$PREFIX/share/pkgconfig

# fetch <url> <dir>: download a source tarball and unpack it as $WORK/<dir>.
fetch() {
    [ -d "$WORK/$2" ] && return
    curl -fL --retry 3 -o "$WORK/$2.tar" "$1"
    tar -xf "$WORK/$2.tar" -C "$WORK"
    rm "$WORK/$2.tar"
}

# meson_install <dir> <prefix> [options...]: build $WORK/<dir> into <prefix>.
meson_install() {
    local src=$WORK/$1 prefix=$2
    shift 2
    rm -rf "$src-build"
    meson setup "$src-build" "$src" --prefix="$prefix" --libdir=lib --buildtype=release "$@"
    meson install -C "$src-build"
}

if ! command -v nasm >/dev/null; then
    fetch "https://deb.debian.org/debian/pool/main/n/nasm/nasm_$NASM_VERSION.orig.tar.xz" "nasm-$NASM_VERSION"
    (cd "$WORK/nasm-$NASM_VERSION" && ./configure && make -j"$JOBS" nasm)
    install -Dm755 "$WORK/nasm-$NASM_VERSION/nasm" "$PREFIX/bin/nasm"
fi

if [ ! -f "$PREFIX/lib/pkgconfig/wayland-client.pc" ]; then
    fetch "https://deb.debian.org/debian/pool/main/w/wayland/wayland_$WAYLAND_VERSION.orig.tar.gz" "wayland-$WAYLAND_VERSION"
    meson_install "wayland-$WAYLAND_VERSION" "$PREFIX" -Ddocumentation=false -Dtests=false -Ddtd_validation=false
fi

if [ ! -f "$PREFIX/share/pkgconfig/wayland-protocols.pc" ]; then
    # Upstream release: Debian's pool drops superseded versions.
    fetch "https://gitlab.freedesktop.org/wayland/wayland-protocols/-/releases/$WAYLAND_PROTOCOLS_VERSION/downloads/wayland-protocols-$WAYLAND_PROTOCOLS_VERSION.tar.xz" \
        "wayland-protocols-$WAYLAND_PROTOCOLS_VERSION"
    meson_install "wayland-protocols-$WAYLAND_PROTOCOLS_VERSION" "$PREFIX" -Dtests=false
fi

if [ ! -f "$PREFIX/lib/pkgconfig/libdisplay-info.pc" ]; then
    fetch "https://deb.debian.org/debian/pool/main/libd/libdisplay-info/libdisplay-info_$LIBDISPLAY_INFO_VERSION.orig.tar.bz2" \
        "libdisplay-info-$LIBDISPLAY_INFO_VERSION"
    meson_install "libdisplay-info-$LIBDISPLAY_INFO_VERSION" "$PREFIX" -Ddefault_library=static
fi

if [ ! -f "$PREFIX/lib/pkgconfig/dav1d.pc" ]; then
    fetch "https://github.com/videolan/dav1d/archive/refs/tags/$DAV1D_VERSION.tar.gz" "dav1d-$DAV1D_VERSION"
    meson_install "dav1d-$DAV1D_VERSION" "$PREFIX" -Ddefault_library=static -Denable_tools=false -Denable_tests=false
fi

if [ ! -f "$PREFIX/lib/pkgconfig/libplacebo.pc" ]; then
    # The release tarballs lack the git submodules (glad, jinja, fast_float).
    [ -d "$WORK/libplacebo-$LIBPLACEBO_VERSION" ] ||
        git clone --depth 1 --branch "v$LIBPLACEBO_VERSION" --recurse-submodules --shallow-submodules \
            https://github.com/haasn/libplacebo "$WORK/libplacebo-$LIBPLACEBO_VERSION"
    meson_install "libplacebo-$LIBPLACEBO_VERSION" "$PREFIX" -Dopengl=enabled -Dlcms=enabled \
        -Dvulkan=disabled -Dd3d11=disabled -Dglslang=disabled -Dshaderc=disabled \
        -Dlibdovi=disabled -Dunwind=disabled -Dxxhash=disabled -Ddemos=false -Dtests=false
fi

if [ ! -f "$PREFIX/lib/pkgconfig/ffnvcodec.pc" ]; then
    fetch "https://github.com/FFmpeg/nv-codec-headers/archive/refs/tags/n$NV_CODEC_HEADERS_VERSION.tar.gz" \
        "nv-codec-headers-n$NV_CODEC_HEADERS_VERSION"
    make -C "$WORK/nv-codec-headers-n$NV_CODEC_HEADERS_VERSION" install PREFIX="$PREFIX"
fi

FFMPEG_SRC=$WORK/jellyfin-ffmpeg-$JELLYFIN_FFMPEG_VERSION
if [ ! -f "$PREFIX/lib/pkgconfig/libavcodec.pc" ]; then
    fetch "https://github.com/jellyfin/jellyfin-ffmpeg/archive/refs/tags/v$JELLYFIN_FFMPEG_VERSION.tar.gz" \
        "jellyfin-ffmpeg-$JELLYFIN_FFMPEG_VERSION"
    cd "$FFMPEG_SRC"
    if [ ! -f .patched ]; then
        grep -v -e '^#' -e '^$' debian/patches/series | while read -r p; do
            patch -p1 --forward --quiet < "debian/patches/$p"
        done
        touch .patched
    fi
    # Only what mpv needs. --disable-autodetect keeps the build from picking up
    # whatever else happens to be installed (CUDA LLVM, Vulkan, ...).
    ./configure --prefix="$PREFIX" --extra-version=Jellyfin \
        --enable-shared --disable-static --enable-gpl --enable-version3 \
        --disable-programs --disable-doc --disable-debug --disable-avdevice \
        --disable-autodetect --enable-pthreads --enable-zlib --enable-iconv \
        --enable-gnutls --enable-libdav1d \
        --enable-vaapi --enable-libdrm --enable-ffnvcodec --enable-cuda --enable-nvdec
    make -j"$JOBS"
    make install
fi

if [ ! -f "$PREFIX/lib/pkgconfig/mpv.pc" ]; then
    fetch "https://github.com/mpv-player/mpv/archive/refs/tags/v$MPV_VERSION.tar.gz" "mpv-$MPV_VERSION"
    mpv_options=(
        -Dlibmpv=true -Dcplayer=false
        -Dmanpage-build=disabled -Dhtml-build=disabled -Dpdf-build=disabled
        # What the embedded player relies on: fail the build rather than
        # quietly lose hardware decoding or an audio output.
        -Dgl=enabled -Degl=enabled -Dx11=enabled -Dwayland=enabled -Ddrm=enabled
        -Dvaapi=enabled -Dvaapi-drm=enabled -Dvaapi-x11=enabled -Dvaapi-wayland=enabled
        -Dcuda-hwaccel=enabled -Dcuda-interop=enabled
        -Dpulse=enabled -Dalsa=enabled -Dlcms2=enabled -Duchardet=enabled
        # Unused by the embedded player, or a library whose file name differs
        # between distros.
        -Dlua=disabled -Djavascript=disabled -Dcplugins=disabled -Dlibarchive=disabled
        -Dlibbluray=disabled -Ddvdnav=disabled -Dcdda=disabled -Dlibavdevice=disabled
        -Drubberband=disabled -Dvapoursynth=disabled -Dzimg=disabled -Djpeg=disabled
        -Dpipewire=disabled -Djack=disabled -Dsndio=disabled -Dopenal=disabled
        -Dsdl2-audio=disabled -Dsdl2-video=disabled -Dsdl2-gamepad=disabled
        -Dcaca=disabled -Dsixel=disabled -Dxv=disabled -Dx11-clipboard=disabled
        -Dvdpau=disabled -Dgbm=disabled -Ddmabuf-wayland=disabled
        -Dvulkan=disabled -Dshaderc=disabled -Dspirv-cross=disabled
        # RUNPATH=$ORIGIN finds the FFmpeg libraries shipped next to libmpv.
        # --exclude-libs keeps the static libdisplay-info out of the exports.
        "-Dc_link_args=-Wl,-rpath,\$ORIGIN -Wl,--exclude-libs,ALL"
    )
    meson_install "mpv-$MPV_VERSION" "$PREFIX" "${mpv_options[@]}"
fi

# Ship each library under its soname, the name the dynamic loader looks up.
rm -rf "$OUT"
mkdir -p "$OUT"
for lib in libmpv libavcodec libavformat libavfilter libavutil libswresample libswscale libplacebo; do
    soname=$(readelf -d "$PREFIX/lib/$lib.so" | sed -n 's/.*(SONAME).*\[\(.*\)\]/\1/p')
    cp -L "$PREFIX/lib/$soname" "$OUT/$soname"
    strip --strip-unneeded "$OUT/$soname"
done
ln -s libmpv.so.2 "$OUT/libmpv.so"

# The AppImage brings its own libva: a VA driver only loads into a libva at
# least as new as the one it was built against, and Ubuntu 22.04's is older
# than any current driver. Built last and into its own prefix so FFmpeg and
# mpv stay on the Ubuntu 22.04 API. The deb and rpm use the system libva.
LIBVA_PREFIX=$WORK/libva-prefix
if [ ! -f "$LIBVA_PREFIX/lib/pkgconfig/libva.pc" ]; then
    fetch "https://github.com/intel/libva/archive/refs/tags/$LIBVA_VERSION.tar.gz" "libva-$LIBVA_VERSION"
    # Driver directories of Debian/Ubuntu, Fedora/openSUSE and Arch.
    meson_install "libva-$LIBVA_VERSION" "$LIBVA_PREFIX" \
        -Ddriverdir=/usr/lib/x86_64-linux-gnu/dri:/usr/lib64/dri:/usr/lib/dri \
        -Dwith_x11=yes -Dwith_wayland=yes -Dwith_glx=no -Denable_docs=false
fi
rm -rf "$LIBVA_OUT"
mkdir -p "$LIBVA_OUT"
for lib in libva libva-drm libva-x11 libva-wayland; do
    cp -L "$LIBVA_PREFIX/lib/$lib.so.2" "$LIBVA_OUT/$lib.so.2"
    strip --strip-unneeded "$LIBVA_OUT/$lib.so.2"
done
echo "libmpv for Linux is ready in $OUT (AppImage libva in $LIBVA_OUT)"
