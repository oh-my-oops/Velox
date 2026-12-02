#!/usr/bin/env bash
# Installs the debug app on phones and tablets over Wi-Fi (Android 11+
# wireless debugging), with no USB cable.
#
#   android/scripts/install-wireless.sh [--build] [--pair]
#
#   --build  rebuild the APK first (it is also built when missing)
#   --pair   pair one more device first, even if others are connected
#
# On the device, turn on Developer options → Wireless debugging. The device must
# be on the same Wi-Fi as this computer. When no paired device is found, the
# script shows a QR code: scan it under "Pair device with QR code". Pairing is
# remembered, so later runs only need Wireless debugging turned on.
set -euo pipefail

ANDROID_DIR=$(cd "$(dirname "$0")/.." && pwd)
# The SDK's adb first: distro builds of adb may lack mDNS.
ADB=${ANDROID_HOME:-$HOME/Android/Sdk}/platform-tools/adb
[ -x "$ADB" ] || ADB=$(command -v adb)
APK=$ANDROID_DIR/app/build/outputs/apk/debug/app-debug.apk
build=false pair_new=false
for arg in "$@"; do
    case $arg in
        --build) build=true ;;
        --pair) pair_new=true ;;
        *) echo "usage: $0 [--build] [--pair]" >&2; exit 2 ;;
    esac
done

if $build || [ ! -f "$APK" ]; then
    # Gradle needs JDK 21; the system Java may be newer.
    [ -d /opt/android-studio/jbr ] && export JAVA_HOME=${JAVA_HOME:-/opt/android-studio/jbr}
    (cd "$ANDROID_DIR" && ./gradlew :app:assembleDebug -q)
fi

devices() { "$ADB" devices | awk 'NR > 1 && $2 == "device" {print $1}'; }

# Devices with Wireless debugging on announce themselves over mDNS. Only the
# paired ones accept the connection. adb also connects paired devices by itself,
# under their service name; using that name too keeps one entry per device.
connect_known() {
    "$ADB" mdns services | awk '$2 == "_adb-tls-connect._tcp" {print $1 "." $2}' | while read -r service; do
        timeout 10 "$ADB" connect "$service" >/dev/null 2>&1 || true
    done
}

# The QR code holds a service name and a password. The device then announces
# that name over mDNS, and adb pairs with the address it announces.
pair() {
    command -v qrencode >/dev/null || { echo "Install qrencode first." >&2; exit 1; }
    local name pass qr addr deadline
    name=velox-$RANDOM$RANDOM
    pass=$(od -An -N9 -tx1 /dev/urandom | tr -d ' \n')
    qr="WIFI:T:ADB;S:$name;P:$pass;;"
    echo "On the device: Wireless debugging → Pair device with QR code, then scan:"
    qrencode -t ANSIUTF8 "$qr"
    png=${TMPDIR:-/tmp}/velox-pair-$$.png
    trap 'rm -f "$png"' EXIT
    qrencode -s 12 -o "$png" "$qr"
    opener=$(command -v xdg-open || command -v open || true)
    [ -n "$opener" ] && "$opener" "$png" >/dev/null 2>&1 &
    deadline=$((SECONDS + 600))
    until addr=$("$ADB" mdns services | awk -v n="$name" '$1 == n {print $3}') && [ -n "$addr" ]; do
        [ $SECONDS -lt $deadline ] || { echo "No device scanned the code. Is it on the same Wi-Fi?" >&2; exit 1; }
        sleep 1
    done
    "$ADB" pair "$addr" "$pass"
}

"$ADB" start-server >/dev/null
# A server started by an adb without mDNS can't discover devices: restart it.
"$ADB" mdns check >/dev/null 2>&1 || { "$ADB" kill-server; "$ADB" start-server >/dev/null; }
# mDNS answers take a moment after the adb server starts.
for _ in 1 2 3 4 5; do connect_known; [ -n "$(devices)" ] && break; sleep 1; done
if $pair_new || [ -z "$(devices)" ]; then
    before=$(devices)
    pair
    for _ in $(seq 30); do connect_known; [ "$(devices)" != "$before" ] && break; sleep 1; done
fi
[ -n "$(devices)" ] || { echo "No device connected." >&2; exit 1; }

for serial in $(devices); do
    echo "Installing on $serial ($("$ADB" -s "$serial" shell getprop ro.product.model | tr -d '\r'))"
    # Only for the user on screen: by default Android also installs into work
    # profiles and dual-app spaces, which shows a second app icon.
    "$ADB" -s "$serial" install -r --user current "$APK" || {
        echo "If it says UPDATE_INCOMPATIBLE, a debug build from another computer is installed." >&2
        echo "To keep its data, copy that computer's ~/.android/debug.keystore here and run with --build." >&2
        echo "Otherwise remove it, then run this again:" >&2
        echo "  $ADB -s $serial uninstall org.ohmyoops.velox.debug" >&2
        exit 1
    }
done
