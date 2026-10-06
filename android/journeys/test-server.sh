#!/usr/bin/env bash
# Starts a throwaway Velox server with the data the journeys expect, on port 18099
# (the emulator reaches it at http://10.0.2.2:18099). Needs go, ffmpeg and curl.
#
#   android/journeys/test-server.sh <work dir>
set -euo pipefail

mkdir -p "${1:?usage: $0 <work dir>}"
DIR=$(cd "$1" && pwd)
REPO=$(cd "$(dirname "$0")/../.." && pwd)
API=http://127.0.0.1:18099/api
ALBUM="$DIR/media/music/Test Artist/Velox Test Album"
SECOND="$DIR/media/music/Another Artist/Second Album"
mkdir -p "$DIR/data" "$DIR/media/movies" "$DIR/media/newmusic" "$ALBUM" "$SECOND"

# Three-minute songs, so playback doesn't move on by itself while a journey runs.
tone() { ffmpeg -loglevel error -y -f lavfi -i "sine=frequency=$1:duration=180" "${@:2}"; }
tags=(-metadata artist="Test Artist" -metadata album_artist="Test Artist" -metadata album="Velox Test Album" -metadata date=2024 -metadata genre=Pop)
lyrics=$'[00:00.00]Morning light is coming\n[00:05.00]Open up the window\n[00:10.00]Let the music play\n[00:15.00]Sing along with Velox\n[00:20.00]Here comes the end'
ffmpeg -loglevel error -y -f lavfi -i "color=c=0xc0392b:s=500x500" -frames:v 1 "$ALBUM/cover.jpg"
tone 440 "${tags[@]}" -metadata title="Morning Light" -metadata track=1/3 -metadata LYRICS="$lyrics" "$ALBUM/01 - Morning Light.flac"
tone 523 "${tags[@]}" -metadata title="Evening Walk" -metadata track=2/3 "$ALBUM/02 - Evening Walk.mp3"
tone 659 "${tags[@]}" -metadata title="Night Drive" -metadata track=3/3 -c:a libopus "$ALBUM/03 - Night Drive.opus"
tone 330 -metadata artist="Another Artist" -metadata album_artist="Another Artist" -metadata album="Second Album" \
  -metadata title="AAC Song" -metadata track=1/1 -metadata date=2023 "$SECOND/01 - AAC Song.m4a"
# Kept outside the library; 07-watched-song.xml moves it into NEW_MUSIC_DIR.
tone 392 -metadata title="Watched Song" -metadata artist="Watch Artist" -metadata album="Watch Album" "$DIR/Watched Song.mp3"

(cd "$REPO/backend" && go build -o "$DIR/velox" ./cmd/server)
VELOX_DATA_DIR="$DIR/data" VELOX_PORT=18099 VELOX_HOST=127.0.0.1 "$DIR/velox" > "$DIR/server.log" 2>&1 &
PID=$!
until curl -sf "$API/health" > /dev/null; do sleep 0.5; done

json() { python3 -c "import json,sys; print(json.load(sys.stdin)['data']$1)"; }
curl -sf -X POST "$API/setup" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"secret123","display_name":"Admin"}' > /dev/null
TOKEN=$(curl -sf -X POST "$API/auth/login" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"secret123"}' | json "['access_token']")

# The Movies library stays empty: Home lists the libraries only while there are
# no movies or series (02-home-libraries.xml).
add_library() {
  local id
  id=$(curl -sf -X POST "$API/libraries" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d "{\"name\":\"$1\",\"type\":\"$2\",\"paths\":[\"$3\"]}" | json "['id']")
  curl -sf -X POST "$API/libraries/$id/scan" -H "Authorization: Bearer $TOKEN" > /dev/null
}
add_library Movies movies "$DIR/media/movies"
add_library Music music "$DIR/media/music"

echo "Server pid $PID, log $DIR/server.log"
echo "NEW_MUSIC_DIR=$DIR/media/newmusic"
echo "Before 07-watched-song.xml: mv \"$DIR/Watched Song.mp3\" \"$DIR/media/newmusic/\""
# The proxy doesn't exist, so the online lyrics lookups fail (W12, 11-lyrics-failed.xml).
echo "LRCLIB down, before W12 and 11-lyrics-failed.xml: kill $PID; sleep 1; HTTPS_PROXY=http://127.0.0.1:9 VELOX_DATA_DIR=\"$DIR/data\" VELOX_PORT=18099 VELOX_HOST=127.0.0.1 \"$DIR/velox\" >> \"$DIR/server.log\" 2>&1 &"
