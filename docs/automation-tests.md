# Automation Test Catalog

Every automated or scripted check in the repo, so a test pass doesn't skip any.
When you add a scenario, add a row here.

## What to run

| Changed | Run |
|---------|-----|
| `backend/` | Backend checks, plus the W, J and D scenarios of the feature you touched |
| `webapp/`, `packages/shared/` | Web checks and W1–W11, then a desktop build, the click check and D1–D8 (the desktop app embeds the webapp) |
| `android/` | Android checks and J01–J10 |
| `desktop/` | Desktop build, the click check and D1–D8 |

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
- **From a Claude session:** start podman, the emulator and dbus with `env -u NOTIFY_SOCKET`.
- **Afterwards:** stop the server and delete the work dir.

**Test movie**, needed by W7. Add it after J02:

```sh
D="<work dir>/media/movies/Test Movie (2024)"; mkdir -p "$D"
ffmpeg -loglevel error -f lavfi -i testsrc2=size=1280x720:rate=30:duration=60 -f lavfi -i sine=duration=60 \
  -c:v libx264 -pix_fmt yuv420p -c:a aac "$D/Test Movie (2024).mp4"
```

Then scan the Movies library: Settings → Libraries → Scan, or `POST /api/libraries/{id}/scan`.

## Backend

| Check | Command |
|-------|---------|
| All Go tests | `cd backend && make test` |
| Vet + lint | `cd backend && make lint` (runs golangci-lint v2 only when it is on `PATH`). The code from before 2026-10-06 still has about 130 findings, so check new code with `golangci-lint run --new-from-rev=<base>` |

Notable tests:
- `cmd/server/library_access_test.go`: per-user library access over HTTP, on about 40 routes.
- `internal/apperror/error_test.go`, `internal/handler/respond_test.go`, `internal/middleware/auth_test.go`: the response envelope, error codes, pagination block and middleware errors. Each handler's `*_test.go` checks its module's `errorCode`s.
- `internal/database/migrate/migrate_test.go`: the real migrations.

## Web

**Checks:** `cd webapp && npm run lint && npm run build`. The build runs the TypeScript check.

**Order:** W11 counts the 4 songs of the test server, so run it before W5, J06 and J07 add songs. W6, J08, J09, J10 and D8 all save the admin's preferences: don't run them at the same time.

**Scenarios:** there is no runner. Drive the browser with Playwright MCP against the dev server:
`cd webapp && VITE_API_URL=http://127.0.0.1:18099 npx vite --port 3000 --host 127.0.0.1`.
The MCP only writes inside the repo, so save screenshots under `.playwright-mcp/` and delete them afterwards.

| ID | Scenario | Steps and expected result |
|----|----------|---------------------------|
| W1 | Sign in | Sign in at `/login` as admin. A new server opens the setup wizard: tap "Skip All". The nav bar has "Music". |
| W2 | Play an album | Music → Albums → Velox Test Album → Morning Light. The player bar shows it. Next → Evening Walk. Pause → the button turns into Play. After 3 s, Previous restarts the track; pressing it again goes to the previous track. |
| W3 | Lyrics, up next | Open the full player. Under Lyrics, the synced lines highlight as the song plays ("Open up the window"). Up next lists Evening Walk and Night Drive. |
| W4 | Playlist | Songs → the row's "more" button on Night Drive → Add to playlist → new "Web Mix". The toast reads "Added to Web Mix", and Playlists → Web Mix contains Night Drive. |
| W5 | Add a library, watcher | Settings → Libraries → add "Web Music" (type Music) on an empty folder. Copy a song into the folder and don't scan. Within about 30 s the server lists it: open Songs again and it is there (an open list doesn't refresh by itself). |
| W6 | Preferences | Settings → Preferences → tick Vietnamese (leave English to J08) → Save Changes → reload: it is still ticked. The page shows no message, so also check `GET /api/profile/preferences`. |
| W7 | Video click | Needs the test movie. Open it → Play. A click in the middle of the video pauses it. Wait over 300 ms (a double click toggles fullscreen), then click again: it plays and the time moves. Two 404s for the trickplay manifest are expected. |
| W8 | Real FLAC (optional) | Copy a real FLAC album into the Music folder. Tracks play without `?format=flac`, and Lyrics finds online (LRCLIB) lyrics. Delete the copy afterwards. |
| W9 | Library access | Settings → Users → Add User "kid" → Edit: every library is ticked. Untick the music libraries (Music, and Web Music from W5) → Save → Edit again: they are unticked. Ticking Administrator hides the list. Signed in as kid: no Music tab, `GET /api/libraries` lists only Movies (so does Your Libraries on Home, which shows only while Home has no movies, so not after W7), and `GET /api/music/albums` returns `[]`. |
| W10 | Error text by code | Sign out. Set the language to Vietnamese (`localStorage['velox-language'] = 'vi'`, reload). Sign in as admin with password "wrong": the form shows "Sai tên đăng nhập hoặc mật khẩu". The response is `401 {"error": "Invalid username or password", "errorCode": "AUTH:10001", "statusCode": 401}`. Set the language back to English. |
| W11 | Paged list | Music → Songs: one `GET /api/music/tracks?limit=100` and no second page request. Its body has `"statusCode": 200` and `"pagination": {"page": 1, "pageSize": 100, "totalPages": 1, "total": 4}`. |
| W13 | Reset a forgotten password | Settings → Users → Add User "forgetful" with password `oldpass123`. Edit it: New Password "short" → Save shows "Password must be at least 8 characters"; `newpass456` → Save closes the modal, and `PUT /api/users/{id}/password` returns 200. Edit on your own row has no New Password field. Sign out. On the sign-in page, type "forgetful" and click "Forgot password?": the help ends with `docker exec velox /app/velox reset-password forgetful`. `oldpass123` fails, `newpass456` signs in. Then on the host, `VELOX_DATA_DIR=<work dir>/data <work dir>/velox reset-password forgetful` prints "New password for forgetful: …", and that password signs in. Sign in as admin again. |

## Android

**Checks:**
`cd android && JAVA_HOME=/opt/android-studio/jbr ./gradlew :app:lintDebug :app:ktlintCheck :app:detekt :app:testDebugUnitTest`

**Scenarios:** the Journeys in `android/journeys/`. Setup and run steps are in its README.

- Run headless with `-memory 4096`.
- Reset the app before J01: `adb shell pm clear com.velox.app.debug` and grant notifications.
- Afterwards, run `pm clear` again and stop the emulator.

| ID | Scenario | Depends on |
|----|----------|------------|
| J01 | Sign in to the test server | Fresh app data |
| J02 | Home library cards show their type, not "0 items" | Empty Movies library |
| J03 | Browse music, play an album, Next, Pause | J01 |
| J04 | Lyrics and up next | J01 |
| J05 | Create the "Road Trip" playlist from a song | No "Road Trip" yet |
| J06 | Add a music library (the type list is right) | `NEW_MUSIC_DIR` |
| J07 | A song added to the new library shows up without a scan | Right after J06 |
| J08 | Save preferences | "English" subtitles not ticked yet |
| J09 | Vietnamese reaches the music screens, the dialog and the toast | J05 |
| J10 | A wrong current password shows "Mật khẩu hiện tại không đúng" (AUTH:10005) | J01 |
| J12 | "Forgot password?" shows the reset-password command; an admin sets a new password for "phoneuser" under Users → Edit, and it signs in | J01 |

## Desktop (Linux)

**Build:** `CONTAINER_ENGINE=podman desktop/scripts/build-linux.sh`. In a non-interactive shell, put pnpm on the PATH first: `PATH=$HOME/.local/share/pnpm:$PATH`.

| ID | Scenario | Command |
|----|----------|---------|
| Click | The app survives clicks and typing | `CONTAINER_ENGINE=podman desktop/e2e/click-check.sh` → "app ALIVE" |
| D1–D8 | See below | `CONTAINER_ENGINE=podman desktop/e2e/run.sh [d1 ...]`, with the test server running |

The D scenarios run in order and stop at the first failure (see `desktop/e2e/README.md`):

| ID | Checks |
|----|--------|
| D1 | "Forgot password?" shows the reset-password command, then sign in with the server URL |
| D2 | Velox Test Album shows 3 songs by Test Artist |
| D3 | FLAC plays directly and sound reaches the audio sink |
| D4 | Embedded lyrics show |
| D5 | Next → Evening Walk plays |
| D6 | When Evening Walk ends, Night Drive starts within 1.5 s |
| D7 | Add to playlist "Desktop Mix" shows the toast |
| D8 | Preferences save twice (checked through the API) |

After the user has installed a build, replace `~/.local/bin/velox-desktop.AppImage` with the new one: copy to a temp name, then `mv`.

## Not covered yet

These have no scenario. Check them by hand when you change them:

- **Compilation artists:** the Artists tab should list the singers of a "Various Artists" album, with "N songs" on their card. The test server has no compilation album.
- **Android:** library access (Android has no admin UI for it) and Android Auto browsing.
- **macOS and Windows desktop builds:** they are built and checked by hand.
- **Other features:** Live TV, subtitles (search, download, upload), HLS/transcode fallback, Chromecast and cloud storage libraries.
