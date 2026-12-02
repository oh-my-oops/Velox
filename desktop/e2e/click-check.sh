#!/usr/bin/env bash
# Starts the Linux AppImage under Xvfb in a clean ubuntu:24.04 container, clicks
# and types into the connect page, and reports whether the app survived.
# A left click used to crash the app (see the GtkWindow note in
# desktop/src-tauri/src/linux_embed.rs), so run this before handing over a build.
#
#   CONTAINER_ENGINE=podman desktop/e2e/click-check.sh
set -e

if [ "${1:-}" != --in-container ]; then
    DESKTOP=$(cd "$(dirname "$0")/.." && pwd)
    WORK=$DESKTOP/build/e2e/click
    ENGINE=${CONTAINER_ENGINE:-docker}
    mkdir -p "$WORK/pkg" "$WORK/out"
    cp "$DESKTOP"/build/linux/target/release/bundle/appimage/*.AppImage "$WORK/pkg/velox.AppImage"
    cp "$0" "$WORK/pkg/click-check.sh"
    exec "$ENGINE" run --rm -v "$WORK/pkg:/pkg:ro" -v "$WORK/out:/out" \
        docker.io/library/ubuntu:24.04 bash /pkg/click-check.sh --in-container
fi

export DEBIAN_FRONTEND=noninteractive
apt-get update -qq >/dev/null
apt-get install -y -qq libasound2t64 libgles2 ca-certificates xvfb xauth dbus xdotool \
  libgl1-mesa-dri libgl1 libegl1 libfontconfig1 imagemagick >/tmp/install.log 2>&1 ||
  { tail -20 /tmp/install.log; exit 1; }
cp /pkg/velox.AppImage /tmp/
export APPIMAGE_EXTRACT_AND_RUN=1 XDG_DATA_HOME=/tmp/data XDG_CONFIG_HOME=/tmp/cfg XDG_CACHE_HOME=/tmp/cache XDG_RUNTIME_DIR=/tmp/run
mkdir -p /tmp/run && chmod 700 /tmp/run
Xvfb :99 -screen 0 1280x800x24 >/dev/null 2>&1 &
sleep 2
export DISPLAY=:99 GDK_BACKEND=x11
dbus-run-session -- bash -c '
  /tmp/velox.AppImage > /out/app.log 2>&1 & pid=$!
  sleep 12
  import -window root /out/before.png
  # Click the server URL field of the connect page and type into it, then click empty space.
  xdotool mousemove 550 353 click 1; sleep 1; xdotool type --delay 50 clicktest; sleep 1
  xdotool mousemove 640 700 click 1; sleep 2
  import -window root /out/after.png
  kill -0 $pid 2>/dev/null && echo "RESULT: app ALIVE after clicks" || echo "RESULT: app DIED after click"
'
grep -m2 -e panicked -e "Result::unwrap" /out/app.log || echo "no panic in log"
