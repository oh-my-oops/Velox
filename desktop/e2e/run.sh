#!/usr/bin/env bash
# Runs e2e.py against the Linux AppImage in a throwaway ubuntu:22.04 container.
# Needs Docker, or Podman with CONTAINER_ENGINE=podman, the AppImage from
# desktop/scripts/build-linux.sh, and the server from
# android/journeys/test-server.sh on 127.0.0.1:18099.
#
#   desktop/e2e/run.sh [d1 d2 ...]
set -euo pipefail

E2E=$(cd "$(dirname "$0")" && pwd)
DESKTOP=$(dirname "$E2E")
WORK=$DESKTOP/build/e2e
ENGINE=${CONTAINER_ENGINE:-docker}
export CONTAINER_ENGINE=$ENGINE
mkdir -p "$WORK/pkg" "$WORK/out"
cp "$DESKTOP"/build/linux/target/release/bundle/appimage/*.AppImage "$WORK/pkg/velox.AppImage"
cp "$E2E/setup.sh" "$WORK/pkg/"

# tauri-driver is built once, in the same image (and glibc) as the AppImage.
if [ ! -x "$WORK/pkg/bin/tauri-driver" ]; then
    "$ENGINE" run --rm -v "$WORK/pkg:/out" velox-desktop-linux-builder \
        cargo install tauri-driver --locked --root /out
fi

rm -f "$WORK/out/ready"
"$ENGINE" rm -f velox-e2e >/dev/null 2>&1 || true
"$ENGINE" run -d --name velox-e2e --network host -v "$WORK/pkg:/pkg:ro" -v "$WORK/out:/out" \
    docker.io/library/ubuntu:22.04 /pkg/setup.sh >/dev/null
trap '"$ENGINE" rm -f velox-e2e >/dev/null' EXIT
until [ -e "$WORK/out/ready" ]; do
    if [ "$("$ENGINE" inspect -f '{{.State.Running}}' velox-e2e)" != true ]; then
        "$ENGINE" logs velox-e2e
        exit 1
    fi
    sleep 1
done

python3 "$E2E/e2e.py" "$WORK/out" "$@"
