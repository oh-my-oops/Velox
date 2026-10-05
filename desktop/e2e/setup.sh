#!/bin/bash
# Runs inside ubuntu:22.04 (the AppImage's build base) with --network host:
# a virtual display, PipeWire with a null sink and tauri-driver on
# 127.0.0.1:4444, so e2e.py on the host can drive the desktop app.
set -e
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq >/dev/null
apt-get install -y -qq xvfb dbus webkit2gtk-driver pipewire pipewire-pulse wireplumber pulseaudio-utils \
  libgl1-mesa-dri libgl1 libegl1 libfontconfig1 fonts-dejavu-core >/tmp/install.log 2>&1 ||
  { tail -20 /tmp/install.log; exit 1; }

cd /opt && /pkg/velox.AppImage --appimage-extract >/dev/null && mv squashfs-root velox
export XDG_DATA_HOME=/tmp/data XDG_CONFIG_HOME=/tmp/cfg XDG_CACHE_HOME=/tmp/cache XDG_RUNTIME_DIR=/tmp/run
mkdir -p /tmp/run && chmod 700 /tmp/run
Xvfb :99 -screen 0 1280x800x24 >/out/xvfb.log 2>&1 &
export DISPLAY=:99 GDK_BACKEND=x11 TAURI_WEBVIEW_AUTOMATION=true
# Not PulseAudio: its null sink's clock stops while a stream is paused, so
# every resume waits as long as the pause lasted.
exec dbus-run-session -- bash -c '
  pipewire >/out/pipewire.log 2>&1 &
  sleep 1
  wireplumber >/out/wireplumber.log 2>&1 &
  pipewire-pulse >/out/pipewire-pulse.log 2>&1 &
  sleep 2
  pactl load-module module-null-sink sink_name=e2e >/dev/null && pactl set-default-sink e2e
  /pkg/bin/tauri-driver --native-driver /usr/bin/WebKitWebDriver >/out/driver.log 2>&1 &
  sleep 2
  touch /out/ready
  sleep infinity
'
