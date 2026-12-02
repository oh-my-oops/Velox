#!/usr/bin/env bash
# A fake physical remote for the Google TV emulator (emulator-5558). Keys sent with
# `adb shell input keyevent` come from a virtual keyboard, and Compose text fields don't let
# their D-pad keys move the focus, so this registers a D-pad through the emulator's uinput.
#
#   android/journeys/tv/remote.sh start              register the remote
#   android/journeys/tv/remote.sh right ok back      press keys, 0.5 s apart
#   android/journeys/tv/remote.sh stop
#
# Keys: up, down, left, right, ok, back, home, play. The remote dies when the adb server
# restarts, and keys then do nothing: run stop, then start.
set -euo pipefail

SERIAL=emulator-5558
FIFO=/tmp/velox-tv-remote.fifo
PIDS=/tmp/velox-tv-remote.pids

case ${1:?usage: $0 start | stop | <keys>} in
  start)
    rm -f "$FIFO"
    mkfifo "$FIFO"
    # Holds the FIFO open, so uinput keeps reading between key presses.
    nohup sleep infinity > "$FIFO" 2> /dev/null &
    echo $! > "$PIDS"
    nohup adb -s "$SERIAL" shell uinput - < "$FIFO" > /dev/null 2>&1 &
    echo $! >> "$PIDS"
    sleep 1
    echo '{"id":1,"command":"register","name":"TV Remote","vid":6353,"pid":1,"bus":"usb","configuration":[{"type":100,"data":[1]},{"type":101,"data":[103,108,105,106,353,158,172,164]}]}' > "$FIFO"
    sleep 1
    ;;
  stop)
    kill $(cat "$PIDS") 2> /dev/null || true
    rm -f "$FIFO" "$PIDS"
    ;;
  *)
    for key in "$@"; do
      case $key in
        up) code=103 ;;
        down) code=108 ;;
        left) code=105 ;;
        right) code=106 ;;
        ok) code=353 ;;
        back) code=158 ;;
        home) code=172 ;;
        play) code=164 ;;
        *) echo "unknown key: $key" >&2; exit 1 ;;
      esac
      printf '{"id":1,"command":"inject","events":[1,%d,1,0,0,0]}\n{"id":1,"command":"delay","duration":60}\n{"id":1,"command":"inject","events":[1,%d,0,0,0,0]}\n' \
        "$code" "$code" > "$FIFO"
      sleep 0.5
    done
    ;;
esac
