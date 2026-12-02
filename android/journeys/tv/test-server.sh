#!/usr/bin/env bash
# Starts a throwaway Velox server for the Google TV scenarios, on port 18098 (the emulator
# reaches it at http://10.0.2.2:18098). Needs go, ffmpeg, curl, and VELOX_TMDB_API_KEY in
# the repo's .env: without TMDb, the episodes get no series and nothing gets a poster.
#
#   android/journeys/tv/test-server.sh <work dir>
set -euo pipefail

mkdir -p "${1:?usage: $0 <work dir>}"
DIR=$(cd "$1" && pwd)
REPO=$(cd "$(dirname "$0")/../../.." && pwd)
API=http://127.0.0.1:18098/api
MOVIES="$DIR/media/movies"
SHOW="$DIR/media/tv/Breaking Bad"
mkdir -p "$DIR/data" "$MOVIES/Big Buck Bunny (2008)" "$MOVIES/Sintel (2010)" "$SHOW/Season 01" "$SHOW/Season 02"

# Real titles, so TMDb finds them. Big Buck Bunny lasts three minutes and has two audio tracks
# and two untitled subtitle tracks, each with a numbered line every 3 s. The English track is
# mono, the Vietnamese one stereo at 48 kHz: `dumpsys media.audio_flinger` tells which one plays.
srt() {
  python3 - "$1" "$2" << 'PY'
import sys
prefix, out = sys.argv[1], sys.argv[2]
with open(out, "w") as f:
    for i in range(60):
        ts = lambda t: f"00:{t // 60:02d}:{t % 60:02d},000"
        f.write(f"{i + 1}\n{ts(i * 3)} --> {ts(i * 3 + 3)}\n{prefix} {i + 1}\n\n")
PY
}
srt "English line" "$DIR/en.srt"
srt "Dòng tiếng Việt" "$DIR/vi.srt"
ffmpeg -loglevel error -y -f lavfi -i "testsrc2=s=1280x720:r=24:d=180" \
  -f lavfi -i "sine=frequency=440:duration=180" -f lavfi -i "sine=frequency=660:duration=180:sample_rate=48000" \
  -i "$DIR/en.srt" -i "$DIR/vi.srt" -map 0:v -map 1:a -map 2:a -map 3:s -map 4:s \
  -c:v libx264 -preset ultrafast -pix_fmt yuv420p -c:a aac -ac:a:1 2 -c:s srt \
  -metadata:s:a:0 language=eng -metadata:s:a:0 title=English -metadata:s:a:1 language=vie -metadata:s:a:1 title=Vietnamese \
  -metadata:s:s:0 language=eng -metadata:s:s:1 language=vie "$MOVIES/Big Buck Bunny (2008)/Big Buck Bunny (2008).mkv"
clip() {
  ffmpeg -loglevel error -y -f lavfi -i "testsrc2=s=1280x720:r=24:d=60" -f lavfi -i "sine=frequency=500:duration=60" \
    -c:v libx264 -preset ultrafast -pix_fmt yuv420p -c:a aac "$1"
}
clip "$MOVIES/Sintel (2010)/Sintel (2010).mp4"
clip "$SHOW/Season 01/Breaking Bad - S01E01.mkv"
clip "$SHOW/Season 01/Breaking Bad - S01E02.mkv"
clip "$SHOW/Season 02/Breaking Bad - S02E01.mkv"

(cd "$REPO/backend" && go build -o "$DIR/velox" ./cmd/server)
TMDB=$(grep '^VELOX_TMDB_API_KEY=' "$REPO/.env" | cut -d= -f2- | tr -d '"')
VELOX_TMDB_API_KEY="$TMDB" VELOX_DATA_DIR="$DIR/data" VELOX_PORT=18098 VELOX_HOST=127.0.0.1 \
  "$DIR/velox" > "$DIR/server.log" 2>&1 &
PID=$!
until curl -sf "$API/health" > /dev/null; do sleep 0.5; done

json() { python3 -c "import json,sys; print(json.load(sys.stdin)['data']$1)"; }
curl -sf -X POST "$API/setup" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"secret123","display_name":"Admin"}' > /dev/null
TOKEN=$(curl -sf -X POST "$API/auth/login" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"secret123"}' | json "['access_token']")
add_library() {
  local id
  id=$(curl -sf -X POST "$API/libraries" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d "{\"name\":\"$1\",\"type\":\"$2\",\"paths\":[\"$3\"]}" | json "['id']")
  curl -sf -X POST "$API/libraries/$id/scan" -H "Authorization: Bearer $TOKEN" > /dev/null
}
add_library Movies movies "$MOVIES"
add_library "TV Shows" tvshows "$DIR/media/tv"

echo "Server pid $PID, log $DIR/server.log"
