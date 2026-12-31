# Automation Test Catalog

Every automated or scripted check in the repo, so a test pass doesn't skip any.
When you add a scenario, add a row here.

## What to run

| Changed | Run |
|---------|-----|
| `backend/` | Backend checks, plus the W, J and D scenarios of the feature you touched |
| `webapp/`, `packages/shared/` | Web checks and W1–W24, then a desktop build, the click check and D1–D15 (the desktop app embeds the webapp) |
| `android/` | Android checks, J01–J23 and T01–T10 |
| `desktop/` | Desktop build, `cargo test` in `desktop/src-tauri`, the click check and D1–D15 |

Before reporting, list which scenarios passed, failed or were skipped, and why.

## Test server

`android/journeys/test-server.sh <work dir>` builds the backend and starts it on
`127.0.0.1:18099`. The emulator reaches it at `http://10.0.2.2:18099`.

- **Account:** `admin` / `secret123`. The script creates it on the throwaway server.
- **Movies library:** stays empty, because J02 needs that.
- **Music library:**
  - "Velox Test Album" by Test Artist: Morning Light (`.flac`, with synced lyrics), Evening Walk (`.mp3`) and Night Drive (`.opus`), three minutes each.
  - "Second Album" by Another Artist: AAC Song (`.m4a`).
- **Extra files:**
  - `NEW_MUSIC_DIR`: an empty folder that J06 adds as a library.
  - `Watched Song.mp3`: kept outside the libraries. J07 moves it into `NEW_MUSIC_DIR`.
- **LRCLIB down** (W12, J11): the script also prints a command that restarts the server with `HTTPS_PROXY` pointing nowhere, so online lyrics lookups fail. Run W12 and J11 last, after the D scenarios.
- **From a Claude session:** start podman, the emulator and dbus with `env -u NOTIFY_SOCKET`.
- **Afterwards:** stop the server and delete the work dir.

**Test movie**, needed by W7. Add it after J02:

```sh
D="<work dir>/media/movies/Test Movie (2024)"; mkdir -p "$D"
ffmpeg -loglevel error -f lavfi -i testsrc2=size=1280x720:rate=30:duration=60 -f lavfi -i sine=duration=60 \
  -c:v libx264 -pix_fmt yuv420p -c:a aac "$D/Test Movie (2024).mp4"
```

Then scan the Movies library: Settings → Libraries → Scan, or `POST /api/libraries/{id}/scan`.

**Long test movie**, needed by W23, W24 and J23. Add it after J02 as well. Ten minutes with two audio
tracks: English (mono, the default) and Vietnamese (stereo, 48 kHz), so
`adb shell dumpsys media.audio_flinger` tells which one an Android player plays. The picture's
top-left corner shows its time. TMDb may rename it "Crayon Shin-chan the Movie: Our Dinosaur Diary".

```sh
D="<work dir>/media/movies/Long Movie (2024)"; mkdir -p "$D"
ffmpeg -loglevel error -f lavfi -i testsrc2=size=1280x720:rate=24:duration=600 \
  -f lavfi -i sine=frequency=440:duration=600 -f lavfi -i sine=frequency=660:duration=600:sample_rate=48000 \
  -map 0:v -map 1:a -map 2:a -c:v libx264 -preset ultrafast -pix_fmt yuv420p -c:a aac -ac:a:1 2 \
  -metadata:s:a:0 language=eng -metadata:s:a:0 title=English \
  -metadata:s:a:1 language=vie -metadata:s:a:1 title=Vietnamese "$D/Long Movie (2024).mkv"
```

## Backend

| Check | Command |
|-------|---------|
| All Go tests | `cd backend && make test` |
| Vet + lint | `cd backend && make lint` (runs golangci-lint v2 only when it is on `PATH`). The code from before 2026-10-06 still has about 130 findings, so check new code with `golangci-lint run --new-from-rev=<base>` |

Notable tests:
- `cmd/server/library_access_test.go`: per-user library access over HTTP, on about 40 routes.
- `internal/apperror/error_test.go`, `internal/handler/respond_test.go`, `internal/middleware/auth_test.go`: the response envelope, error codes, pagination block and middleware errors. Each handler's `*_test.go` checks its module's `errorCode`s.
- `internal/database/migrate/migrate_test.go`: the real migrations.
- `internal/handler/subsonic_test.go`: the Subsonic API (`/rest/`): token and password sign in, XML and JSON shape, library access, stream with Range, cover art, favorites, playlists, lyrics.

## Web

**Checks:** `cd webapp && npm run lint && npm run build`. The build runs the TypeScript check.

**Order:** W11 counts the 4 songs of the test server, so run it before W5, J06 and J07 add songs. W6, J08, J09, J10 and D8 all save the admin's preferences: don't run them at the same time.

**Scenarios:** there is no runner. Drive the browser with Playwright MCP against the dev server:
`cd webapp && VITE_API_URL=http://127.0.0.1:18099 npx vite --port 3000 --host 127.0.0.1`.
The MCP only writes inside the repo, so save screenshots under `.playwright-mcp/` and delete them afterwards.
Open a movie from its page (Resume or Play): Chrome blocks sound autoplay on a `/watch/{id}` opened by URL with no click first, and the video waits paused.

| ID | Scenario | Steps and expected result |
|----|----------|---------------------------|
| W1 | Sign in | Sign in at `/login` as admin. A new server opens the setup wizard: tap "Skip All". The nav bar has "Music". |
| W2 | Play an album | Music → Albums → Velox Test Album → Morning Light. The player bar shows it. Next → Evening Walk. Pause → the button turns into Play. After 3 s, Previous restarts the track; pressing it again goes to the previous track. |
| W3 | Lyrics, up next | Open the full player. Under Lyrics, the synced lines highlight as the song plays ("Open up the window"). Up next lists Evening Walk and Night Drive. |
| W4 | Playlist | Songs → the row's "more" button on Night Drive (it shows on hover) → Add to playlist → new "Web Mix". The toast reads "Added to Web Mix", and Playlists → Web Mix contains Night Drive. |
| W5 | Add a library, watcher | Settings → Libraries → add "Web Music" (type Music) on an empty folder. Copy a song into the folder and don't scan. Within about 30 s the server lists it: open Songs again and it is there (an open list doesn't refresh by itself). |
| W6 | Preferences | Settings → Preferences → tick Vietnamese (leave English to J08) → Save Changes → reload: it is still ticked. The page shows no message, so also check `GET /api/profile/preferences`. |
| W7 | Video click | Needs the test movie. Open it → Play. A click in the middle of the video pauses it. Wait over 300 ms (a double click toggles fullscreen), then click again: it plays and the time moves. Two 404s for the trickplay manifest are expected. |
| W8 | Real FLAC (optional) | Copy a real FLAC album into the Music folder. Tracks play without `?format=flac`, and Lyrics finds online (LRCLIB) lyrics. Delete the copy afterwards. |
| W9 | Library access | Settings → Users → Add User "kid" → Edit: every library is ticked. Untick the music libraries (Music, and Web Music from W5) → Save → Edit again: they are unticked. Ticking Administrator hides the list. Signed in as kid: no Music tab, `GET /api/libraries` lists only Movies (so does Your Libraries on Home, which shows only while Home has no movies, so not after W7), and `GET /api/music/albums` returns `[]`. |
| W10 | Error text by code | Sign out. Set the language to Vietnamese (`localStorage['velox-language'] = 'vi'`, reload). Sign in as admin with password "wrong": the form shows "Sai tên đăng nhập hoặc mật khẩu". The response is `401 {"error": "Invalid username or password", "errorCode": "AUTH:10001", "statusCode": 401}`. Set the language back to English. |
| W11 | Paged list | Music → Songs: one `GET /api/music/tracks?sort=title&offset=0&limit=100` and no request for a second page. Its body has `"statusCode": 200` and `"pagination": {"page": 1, "pageSize": 100, "totalPages": 1, "total": 4}`. |
| W12 | Lyrics lookup failed | Needs LRCLIB down (see Test server). The server looks a song's lyrics up online only once, and the right panel asks for them as soon as a song plays, so first forget AAC Song's lookup: `sqlite3 <work dir>/data/velox.db "UPDATE music_tracks SET lyrics_fetched_at = NULL WHERE title = 'AAC Song'"`. Second Album → AAC Song → open the full player. Lyrics reads "Lyrics could not be loaded. Try again later." above a Retry button, not "No lyrics for this song". `GET /api/music/tracks/{id}/lyrics` returns `502` with `"errorCode": "MUSIC:10012"`. The message takes about 7 s, because the page retries the request 3 times. Retry sends it again and the same message comes back. |
| W13 | Reset a forgotten password | Settings → Users → Add User "forgetful" with password `oldpass123`. Edit it: New Password "short" → Save shows "Password must be at least 8 characters"; `newpass456` → Save closes the modal, and `PUT /api/users/{id}/password` returns 200. Edit on your own row has no New Password field. Sign out. On the sign-in page, type "forgetful" and click "Forgot password?": the help ends with `docker exec velox /app/velox reset-password forgetful`. `oldpass123` fails, `newpass456` signs in. Then on the host, `VELOX_DATA_DIR=<work dir>/data <work dir>/velox reset-password forgetful` prints "New password for forgetful: …", and that password signs in. Sign in as admin again. |
| W14 | Quality filter | Music → Albums → "Lossless": only Velox Test Album is left. "Hi-Res": "Nothing matches your search." "Any format" brings every album back. Songs → "Lossless": only Morning Light. |
| W15 | Format, signal path | Play Morning Light. Under the title in the right panel: a "Lossless" badge and "FLAC · 16-bit / 44.1 kHz". Its Signal path card: Source "FLAC · 16-bit · 44.1 kHz · Mono · 124 kbps", Stream "Original file", Processing "None", Output "Browser audio output". Clicking the format opens the full player on Sound, which ends with the same signal path. Evening Walk shows "MP3 · 64 kbps" with no badge. |
| W16 | Sleep timer | Full player → the clock button → "15 minutes": the button counts down from 15:00. "Turn off timer" stops it. Then "End of this song" and seek to the last seconds: when the song ends, the next one is loaded but paused. |
| W17 | Listening history | Music → History reads "Songs you listen to show up here." Play Night Drive for 90 s (half its length): it shows under "Recently played". Add older plays (the server drops a repeat of the same song within 30 s): `sqlite3 <work dir>/data/velox.db "INSERT INTO music_plays (user_id, track_id, played_at) VALUES (1, <AAC Song>, datetime('now','-2 hours')), (1, <AAC Song>, datetime('now','-3 hours')), (1, <AAC Song>, datetime('now','-4 hours')), (1, <Evening Walk>, datetime('now','-2 hours')), (1, <Evening Walk>, datetime('now','-3 hours'))"`, with the songs' track ids. "Most played" lists AAC Song "3 plays", then Evening Walk "2 plays", then Night Drive "1 play". "Clear history" → OK: the empty message is back. |
| W18 | ReplayGain | `GET /api/music/tracks` gives every song a `replaygain.track_gain` (the server measures loudness after a scan; Morning Light +3.8). Play Morning Light → full player → Sound → ReplayGain "Track": "This song: +3.8 dB (Track)", and the signal path's Processing reads "ReplayGain +3.8 dB (Track)". Preamp +3 dB: both read +6.8 dB. Preamp back to 0, "Off": Processing "None" again. |
| W19 | Audio Lab | Needs internet; run it before W12. Sound → Equalizer: switch it on and drag a band: Processing shows "EQ (10 bands)". Headphones → search "HD 650" → "Sennheiser HD 650 oratory1990": "Preamp −6.1 dB", "Measured by oratory1990", Processing "EQ (Sennheiser HD 650)". Crossfeed "Medium", Balance to the right and Mono add "Crossfeed (Medium), Mono, Balance (Right 30%)". Reload: all of it is still set. Then reset the bands, switch the EQ off, Crossfeed "Off", Balance center, Mono off: Processing "None". |
| W20 | Crossfade | Sound → Crossfade 6 s. Songs → play AAC Song and seek to 2:50: at about 2:54 a second `<audio>` starts (Evening Walk fading in while AAC Song fades out) and the player bar moves on to Evening Walk; 6 s later only Evening Walk plays. Album Velox Test Album → Morning Light, seek to the end: Evening Walk starts only when it ends (songs of one album follow one another as they are). Set Crossfade back to Off. |
| W21 | Music workspace | At 1440×900: Your library (left) lists playlists, then albums, then artists. The "Albums" chip keeps only albums, × clears it. Play Velox Test Album: its library row turns red with a speaker icon; the right panel shows Morning Light, its lyrics, About the artist and Next in queue: Evening Walk. The player bar's Queue button turns that panel into the queue. The All tab has Recently added, Your artists and Your playlists, and Most played once there are plays (`POST /api/music/tracks/{id}/plays` adds one). The album's table has a Plays column; Songs has Album and Date added. At 1100×800 the library shrinks to covers; at 390×844 there are no side panels and the mini player floats above the tab bar. |
| W22 | Movies & TV tab | At 390×844 the tab bar reads Home, Movies & TV, Music, Live TV, Browse. Movies & TV opens `/movies`, whose header shows the pills "Movies" (white) and "Series" instead of the title. Series → `/series`, and the tab stays lit. Home → Movies & TV opens `/series` again. At 1440×900 the nav bar still has Movies and Series, and the page shows its "Movies" title, no pills. With `localStorage['velox-language'] = 'vi'` (reload) at 390×844, the tab reads "Phim" and the pills "Phim lẻ" and "Phim bộ". Set the language back to English. |
| W23 | Seek in an HLS session that starts mid-movie | Needs the long test movie. Play it, seek to about 4:00 and pick Quality → 480p in the player settings: without a reload, the console logs `player init — source=hls, sessionOffset=…` with about where it was (the server started the session there). Press → twice, quickly: 0.8 s later the time is about 10 s ahead, not back near 0:10. Quality → Original plays the file again from the same time. |
| W24 | Audio track in the browser | Needs the long test movie, Vietnamese preferred (`PUT /api/profile/preferences` `{"audio_language":"vie"}`) and its progress at 1:00, with nothing saved for it in this browser (delete its entry in `lastPositions` of localStorage's `velox-player`: the app resumes at the further of the two). Play it: the console logs `[Playback Source] Init: preferred=direct, chosen=hls, start=60.00s` (the browser can't seek in the server's remux of the file, so it plays HLS, which carries the track) and the sound is 660 Hz. To measure it, connect the `<video>` to an `AnalyserNode` (`smoothingTimeConstant = 0`) through `createMediaElementSource` and take the loudest bin. → moves about 5 s. Audio → English: it goes on from where it was at 440 Hz; Vietnamese again: HLS from there, 660 Hz. Reload the page: it resumes where it was. Then the end: progress at 9:00 and nothing saved locally, play it: it reaches the end and the video fires `ended`; the server log has that session's `ffmpeg exited … exit_code=0` and no `Restarting FFmpeg to seek timeline` after it, and its video playlist ends with `#EXT-X-ENDLIST`. Set the language back to `""` afterwards. |

## Android

**Checks:**
`cd android && JAVA_HOME=/opt/android-studio/jbr ./gradlew :app:lintDebug :app:ktlintCheck :app:detekt :app:testDebugUnitTest`

**Scenarios:** the Journeys in `android/journeys/`. Setup and run steps are in its README.

- Run headless with `-memory 4096`.
- Reset the app before J01: `adb shell pm clear org.ohmyoops.velox.debug` and grant notifications.
- Afterwards, run `pm clear` again and stop the emulator.

| ID | Scenario | Depends on |
|----|----------|------------|
| J01 | Sign in to the test server | Fresh app data |
| J02 | Home library cards show their type, not "0 items" | Empty Movies library |
| J03 | Browse music, play an album, Next, Pause | J01 |
| J04 | Lyrics and up next replace the cover in the player; Back brings the cover back | J01 |
| J05 | Create the "Road Trip" playlist from a song | No "Road Trip" yet |
| J06 | Add a music library (the type list is right) | `NEW_MUSIC_DIR` |
| J07 | A song added to the new library shows up without a scan | Right after J06 |
| J08 | Save preferences | "English" subtitles not ticked yet |
| J09 | Vietnamese reaches the Movies & TV switch, the music screens, the dialog and the toast | J05 |
| J10 | A wrong current password shows "Mật khẩu hiện tại không đúng" (AUTH:10005) | J01 |
| J11 | A failed online lyrics lookup shows "Lyrics could not be loaded" and Retry, not "No lyrics" (MUSIC:10012) | LRCLIB down and AAC Song's lookup forgotten (J18 plays it, see W12), run last |
| J12 | "Forgot password?" shows the reset-password command; an admin sets a new password for "phoneuser" under Users → Edit, and it signs in | J01 |
| J13 | The "Lossless" format filter keeps only Morning Light in Songs and Velox Test Album in Albums | J01 |
| J14 | Morning Light shows a Lossless badge and "FLAC · 16-bit / 44.1 kHz"; its signal path lists the file, "Original file" and no processing | J01 |
| J15 | Sleep timer: "15 min" counts down, "Turn off timer" stops it | J01 |
| J16 | Listening history: "Clear history" empties it, a song played past half its length shows under "Recently played" | J01 |
| J17 | Sound: ReplayGain "Track" shows the song's gain; the HD 650 headphone EQ loads | J01, internet |
| J18 | Crossfade 6 s: seeking AAC Song near its end, the mini player moves on to the next song about 6 s early | J01 |
| J19 | Download Velox Test Album; with the network off (adb), the app starts offline and plays it; then delete the download | J01 |
| J20 | Downloads belong to the user who made them: "phoneuser" doesn't see the admin's | J12 |
| J21 | Movies and Series share the "Movies & TV" tab: its switch keeps the last choice, and Home's Movies and Series buttons open the right one | J01 |
| J22 | "Scan local network" on the sign-in screen finds the test server at 10.0.2.2:8098; picking it opens the Sign In step, "Connected" | J01, the test server forwarded to the host's port 8098 (see the journey) |
| J23 | Long movie with Vietnamese preferred: it resumes at the saved 1:00 from the file itself with the Vietnamese track, the Audio menu ticks Vietnamese with no "(HLS)", ±5 s land exactly, Quality 480p goes on at the same time, seeking before that HLS session's start plays from there, and the saved progress matches the time shown | J01, the long test movie |

## Google TV

The same APK opens `TvMainActivity` on a TV. The Journeys can't drive it: keys sent with
`adb shell input keyevent` come from a virtual keyboard, and Compose text fields don't let
their D-pad keys move the focus. These scenarios use a fake remote instead.

**Setup:**
- **Emulator:** the `Velox_GoogleTV` AVD (`system-images;android-34;google-tv;x86`, device `tv_1080p`) on port 5558, started like the phone one, with `-memory 4096`. Skip its setup wizard once: `adb -s emulator-5558 shell settings put global device_provisioned 1`, then `settings put secure user_setup_complete 1` and `settings put secure tv_user_setup_complete 1`.
- **App:** install the debug build, reset it with `pm clear org.ohmyoops.velox.debug`, and open it with `adb -s emulator-5558 shell am start -n org.ohmyoops.velox.debug/com.velox.app.TvMainActivity`. The launcher can't open it (no Google account), and it can come back on top after the remote starts: run `am start` again.
- **Server:** `android/journeys/tv/test-server.sh <work dir>` starts one on `127.0.0.1:18098`: Big Buck Bunny (two audio tracks, two untitled subtitle tracks), Sintel, and two seasons of Breaking Bad. It needs `VELOX_TMDB_API_KEY` in the repo's `.env`.
- **Scan:** forward the host's port 8098 to it for T01, and keep it for the whole run (the app keeps the scanned address): `socat TCP-LISTEN:8098,bind=127.0.0.1,reuseaddr,fork TCP:127.0.0.1:18098`.
- **Remote:** `android/journeys/tv/remote.sh start`, then `remote.sh right ok back …` to press keys, and `remote.sh stop` at the end.
- **Typing:** move the focus to a text field (the keyboard opens), `adb -s emulator-5558 shell input text …`, then press back on the remote to close the keyboard.
- **Focus:** the first key on a new page may only show the focus without moving it. To see where the focus is, `adb shell uiautomator dump` and look for `focused="true"`.

| ID | Scenario | Depends on |
|----|----------|------------|
| T01 | The sign-in screen opens with the focus on "Scan local network"; OK lists the server ("Velox <version>" over "10.0.2.2:8098") and moves the focus to it; OK opens the account step with "Connected"; admin / secret123 → Sign In opens Home (dismiss Google TV's "Set up Device Lock" pop-up if it shows, then `am start` again) | Fresh app data, the forward |
| T02 | Home's cards show their pictures, and the landscape ones their title too; Search "bad" shows the Breaking Bad poster; movie pages show the poster and the backdrop | T01 |
| T03 | Big Buck Bunny plays; paused, the OSD shows the time moving and "03:00"; the server log has `PUT /api/profile/progress/…` with status 200 about every 10 s | T01 |
| T04 | In the player, down opens the menu: Subtitles (Off, eng, vie) and Audio (English · AAC 1ch, Vietnamese · AAC 2ch). "eng" shows "English line N" at the bottom, above the controls while the OSD shows. Vietnamese audio moves the tick. Back closes the menu, and OK then pauses | T03 |
| T05 | With the OSD showing, back hides it; back again leaves the player for the movie page, and once more goes Home | T03 |
| T06 | Breaking Bad's page fits on one screen: the info, the "Season 1" and "Season 2" chips, and episode cards with pictures. "Season 2" lists "1. Seven Thirty-Seven", which plays; back, with the OSD hidden (it hides by itself after a few seconds), returns to the series page | T01 |
| T07 | Big Buck Bunny's page reads "2008 \| 3m \| ⭐ 6.5", and PLAY turns white while focused (so does PLAY FIRST EPISODE on Breaking Bad's page). Back puts the focus on the Big Buck Bunny card, not on the drawer | T01 |
| T08 | Back on Home after playing: "Continue Watching" shows the movie with "Nm remaining" and a red bar, and the focus is on the card that was opened. An episode reads "S1E1 · Breaking Bad". The card just watched comes first, and the focus follows it there, also from the 4th card (the row had scrolled) | T03, T06 |
| T09 | With Vietnamese preferred (`PUT /api/profile/preferences` `{"audio_language":"vie"}`) and Big Buck Bunny's progress at 1:00 (`PUT /api/profile/progress/{id}` `{"position":60}`), PLAY starts at about 1:00 from the file itself: the server log has `GET /api/stream/{id}` with status 206, no remux. The menu ticks "Vietnamese · AAC 2ch", `adb -s emulator-5558 shell dumpsys media.audio_flinger` shows the active track as stereo (`00000003`) at 48000 Hz, and right and left jump about 10 s. Set the language back to `""` afterwards | T03 |
| T10 | In the player, down opens the menu: Quality lists Original (720p), 480p, 360p, 240p and Auto, ticked. 480p goes on from where the movie was within about 10 s (the server log has `Starting V2 HLS Encoder` with `start_seg` about the time / 6), and the tick moves to it. Original plays the file again (`GET /api/stream/{id}` 206) from the same time | T03 |
| T11 | The drawer lists Home, Movies, Series, Search, Live TV and Settings; OK on one opens it with the focus on that item, not on Home. Movies shows the Big Buck Bunny and Sintel posters under the sort chips; "Title A-Z" puts Big Buck Bunny first. Series shows Breaking Bad. Back from a movie page puts the focus on its poster; back again goes Home | T01 |
| T12 | On Breaking Bad's page, play an episode without a red bar (e.g. "2. Cat's in the Bag...") for about 20 s; back (once the OSD has hidden itself) returns to the series page with the focus on that card, which now has a red bar | T06 |
| T13 | Settings shows "Signed in as Admin" and "Server: http://10.0.2.2:8098". Tiếng Việt reloads the app in Vietnamese, with the focus on Settings in the drawer: the drawer reads Trang chủ, Phim lẻ, Phim bộ, Tìm kiếm, Truyền hình, Cài đặt, and Home "Tiếp tục xem". "Same as the TV" brings English back; then "Check for updates" reads "You have the latest version." | T01 |
| T14 | Settings → Sign out opens the sign-in screen with the server filled in as `http://10.0.2.2:8098` (no `/api`); signing in again opens Home. A language picked before signing out is still in use after | T13 |

Afterwards, stop the remote, the forward and the server, and delete the work dir.

## Desktop (Linux)

**Build:** `CONTAINER_ENGINE=podman desktop/scripts/build-linux.sh`. In a non-interactive shell, put pnpm on the PATH first: `PATH=$HOME/.local/share/pnpm:$PATH`.

| ID | Scenario | Command |
|----|----------|---------|
| Click | The app survives clicks and typing | `CONTAINER_ENGINE=podman desktop/e2e/click-check.sh` → "app ALIVE" |
| Rust | Unit tests (downloads, the server for downloaded songs, Range, `pactl` parsing, the LAN scan's subnets and health answers) | `cd desktop/src-tauri && cargo test --lib` (needs the distro libmpv and webkit2gtk-4.1) |
| D1–D15 | See below | `CONTAINER_ENGINE=podman desktop/e2e/run.sh [d1 ...]`, with the test server running and ffmpeg on the host |

The D scenarios run in order and stop at the first failure (see `desktop/e2e/README.md`):

| ID | Checks |
|----|--------|
| D1 | "Scan local network" ends with Velox servers or "No Velox server found on this network."; the server URL → Continue → "Connected"; Change goes back to the URL; "Forgot password?" shows the reset-password command; sign in |
| D2 | Velox Test Album shows 3 songs by Test Artist |
| D3 | FLAC plays directly and sound reaches the audio sink |
| D4 | Embedded lyrics show |
| D5 | Next → Evening Walk plays |
| D6 | When Evening Walk ends, Night Drive starts within 1.5 s |
| D7 | Add to playlist "Desktop Mix" shows the toast |
| D8 | Preferences save twice (checked through the API) |
| D9 | Download Velox Test Album: 3 files in the app's music folder, every song marked, the Downloaded tab lists the album |
| D10 | Morning Light plays from its downloaded copy (the app's server on 127.0.0.1), the signal path says "Downloaded copy", and with Mono on (Web Audio) the sink isn't silent |
| D11 | Switching the default sink to a new one (Test-Phones) shows its name and default settings (Mono off); switching back brings Mono back |
| D12 | With the server stopped (SIGSTOP), the app starts on the Downloaded tab with the offline line and plays Evening Walk; Retry goes home once the server is back |
| D13 | "Remove download" in a song's menu deletes its file; the album button downloads it again, then removes all three |
| D14 | With Vietnamese preferred, a three-minute MKV the scenario makes (English 440 Hz, the default, and Vietnamese 660 Hz) resumes at the saved 1:00 from the file itself and plays 660 Hz; → and ← move about 5 s, and the saved progress follows |
| D15 | A ten-minute MPEG-2 movie the scenario makes plays as HLS: it resumes at the saved 1:00, → and ← each start a new session about 5 s away, it plays 440 Hz, and the saved progress follows |

After the user has installed a build, replace `~/.local/bin/velox-desktop.AppImage` with the new one: copy to a temp name, then `mv`.

## Not covered yet

These have no scenario. Check them by hand when you change them:

- **Compilation artists:** the Artists tab should list the singers of a "Various Artists" album, with "N songs" on their card. The test server has no compilation album.
- **Android:** library access (Android has no admin UI for it) and Android Auto browsing.
- **macOS and Windows desktop builds:** they are built and checked by hand. Music downloads and the per-output Audio Lab (CoreAudio, MMDevice) have only been checked on Linux.
- **Desktop confirm dialogs:** the dialog plugin shows them natively, out of the driver's reach; D13 answers "yes" in the page instead.
- **Google TV update notice:** it shows only when the server's latest version (from GitHub's latest release) is newer than the app, so a test build can't trigger it.
- **Subsonic clients:** the API is tested in Go, but real apps (Mochy's Navidrome module, Symfonium…) are checked by hand against the NAS.
- **Other features:** Live TV, subtitles (search, download, upload), the fallback to HLS when direct play fails, Chromecast and cloud storage libraries.
