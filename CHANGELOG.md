# Changelog

## v0.4.3 [2026-12-31]

Highlights: music apps that speak Subsonic can play your Velox library, Dolby movies have sound on Android devices without a Dolby decoder, and OpenSubtitles downloads work again. Optional Android update.

### Added

- **Subsonic API for music apps** (Mochy, Symfonium, Feishin…): browse, search, play, playlists, favorites, lyrics and cover art, signed in with your Velox account. Each user sees only the libraries they have access to.
  - Server address in the app: your Velox address, the same one you open in the browser.
  - Accounts created before this version must sign in to Velox once before a Subsonic app accepts them.
  - Not included: the folder-based browsing of old Subsonic clients, and converting songs to another format or bitrate.

### Fixed

- **Android:**
  - Movies with Dolby sound (AC3, E-AC3) played without sound on phones and tablets that have no Dolby decoder. The app now tells the server what the device can really play, and the server converts the rest.
  - The keyboard covered the username and password fields on the sign-in screen.
  - The number on the notification bell was off centre.
  - Google TV: after playing a movie from further along Continue Watching, the focus jumped to the menu on the left. It now goes back to that movie.
- **Subtitles:**
  - Downloading from OpenSubtitles failed every time.
  - Searching OpenSubtitles found nothing for cloud videos with a meaningless file name. It now searches by the movie's IMDb/TMDb id first.
  - A subtitle inside a cloud video could show up empty or cut short when it was opened while still being extracted, and stayed that way.
- **Music search:** typing the title and the artist together (like "Yêu 5 Rhymastic") now finds the song.
- **Scheduled tasks:** an interval changed right after the server started could go back to the default.

### Notes

- Update the server for Subsonic, subtitles and music search; update the Android app for the Android fixes. Nothing changed in the desktop apps.
- Subsonic apps need your password in a form the server can read, so it is also stored encrypted in the database. The key is `.subsonic_key` in the data folder: keep it private, and include it when you back up or move the server.

## v0.4.2 [2026-12-10]

Server fix release: automatic subtitle translation, as found on a real server after v0.4.1. Nothing changed in the apps (the Android update is optional).

### Fixed

- Automatic subtitle translation got stuck on cloud (Fshare) videos whose only text subtitle is inside the video. Pulling it out means downloading the whole video; one took 44 minutes, past the job's 30-minute limit, so the translation failed, the job stopped about a sixth of the way through the library, and every run downloaded the same video again. Those videos now wait until every other file is done, take turns in random order, and each stops after 10 minutes.
- Automatic subtitle translation skips broken subtitle downloads (a web page or an archive saved as `.srt`), as the subtitle list already does.
- `.ass` subtitle files found next to a video (stored without a format) are now converted before translating too.

### Notes

- Update the server: the fix is on the server side.

## v0.4.1 [2026-12-10]

Server fix release: automatic subtitle translation works again. Optional Android update (the app only gets one new error message).

### Fixed

- Automatic subtitle translation (the job that runs every 6 hours) failed on many movies:
  - It picked Blu-ray picture subtitles (PGS) as the source. Those are images, not text, so they can't be translated. They are now skipped, and movies that only have picture subtitles are left alone (this also stops the server from asking Fshare for those files every run).
  - `.ass`, `.ssa` and `.vtt` subtitle files failed with "no subtitle cues found". They are now converted to SRT before translating.
  - Subtitles tagged `vie`/`eng` didn't count as Vietnamese/English, so movies that already had Vietnamese subtitles got translated again, and English wasn't always used as the source.
- Translating a picture subtitle by hand now says "Image-based subtitles cannot be translated" (`SUBTITLE:10013`) instead of a generic failure.

### Notes

- Update the server: the fix is on the server side.

## v0.4.0 [2026-12-09]

Apps release. Highlights: a fuller Google TV app (Movies, Series, Settings, all in Vietnamese too), videos copied from the middle of a movie now show the right time and stay in sync, and the Android and desktop apps are rebuilt on current libraries. Optional Android update.

### Added

- **Google TV:**
  - Movies and Series pages: poster grids with the phone's sort orders (newest, oldest, rating, A–Z). More posters load as you scroll, and Back returns the focus to the poster you opened.
  - Settings: who is signed in and to which server, Sign out (also how to switch server; the server stays filled in), language (the TV's, English or Vietnamese) and Check for updates.
  - On start, the app tells you once about a newer version; a mandatory one can't be put off.
  - Every text on the TV is in English and Vietnamese.
  - Back from the player on a series page lands on the episode you just watched, with its progress updated.
- **Android tablets in portrait:** Now Playing shows lyrics, up next and sound settings in place of the large cover.

### Fixed

- Videos played without converting (copied) and started from the middle of a movie: the sound was out of sync and the time shown was off by up to several seconds (Android, web, desktop). Needs the updated server.
- Android: the sign-in screen fills in the server as you typed it (without "/api/").
- Android: movie pages show the runtime from the file when the metadata has none.
- Android: the Movies & TV tab remembers Movies or Series after the app restarts.
- Android: the Movies and Series filters and sort orders are in Vietnamese.

### Changed

- Android: built with current libraries (Android Gradle Plugin 9.5, Kotlin 2.4, Compose 2026.12, Media3 1.11, Retrofit 3, OkHttp 5).
- Desktop: Tauri 2.12. The macOS app no longer bundles the Blu-ray library.

### Notes

- Update the server too: the copied-video fix needs it, and it offers this version to Android users as optional.
- **macOS:** Apple Silicon only. The app isn't notarized: on first launch, open System Settings → Privacy & Security and click "Open Anyway" (Homebrew `brew install --cask velox` does this for you).
- Known issues: the Cast button is missing in the Android app; choosing 360p on long movies plays the original file; the bottom tab names on Android phones are still in English.

## v0.3.1 [2026-12-09]

Maintenance release, mostly for the server. Highlights: the server no longer fills its disk with old video segments, users limited to some libraries no longer see traces of the others, and converted videos seek exactly. No Android changes (the APK is rebuilt with the new version number only); the desktop app gets the web fixes below.

### Fixed

- **Disk space:** converted (HLS) video segments are now deleted when playback ends, and leftovers from earlier runs are removed when the server starts. One server had 15 GB of them.
- **Library access** (for users an admin limited to some libraries):
  - Seek thumbnails (trickplay) of other libraries can no longer be opened, and they now need a signed-in user.
  - Playlists hide songs from libraries the user lost access to. They come back if access is given back.
  - "Scan complete" and "New files detected" notifications go only to users who can see that library.
  - A user can no longer stop other people's playback of the same movie.
- Converted video now starts a new segment exactly every 6 seconds (it was 5 or 10 seconds on Intel GPUs), so seeking and resuming land where they should.
- Cloud (FShare) libraries: scanning never added new files.
- Servers with an AMD GPU picked Intel Quick Sync, so every converted video failed to play; they now use VAAPI.
- Web: "Add User" without a display name failed with a generic error; it now uses the username.
- Web on small phones: the A–Z index on Movies and Series was partly hidden behind the music mini player.
- Web: the Movies and Series filters, counts and empty pages are translated into Vietnamese.
- Desktop: confirmation dialogs (delete playlist, clear history, sign out, delete library…) went ahead without waiting for your answer.
- Web and desktop: the Movies & TV tab on phones now remembers whether you were on Movies or Series after the app reopens.
- Setting a user's library access with a library that doesn't exist answers "bad request" instead of a server error.

### Changed

- The server image uses FFmpeg 8 (Jellyfin build) and Go 1.26; libraries updated (bcrypt, JWT, SQLite driver, React Router, i18next, Vite).
- The database cleans up one kind of leftover row (migration 057).

### Notes

- Update the server to get the fixes; all apps keep working with it. Android users don't need to update.

## v0.3.0 [2026-12-02]

9 commits since v0.2.0. Highlights: find your server on the local network and sign in in two steps, playback that keeps your place when you change quality or audio track, and a much better Google TV app. **Read "Before you update" first: the Android and desktop apps get new package names.** Optional Android update.

### Before you update

- **Android:** the app is now `org.ohmyoops.velox` (was `com.velox.app`). Android installs it as a new app next to the old one. Uninstall the old Velox, then sign in again in the new one. Offline downloads from the old app are not carried over.
- **Desktop:** the app's data folder changed (`org.ohmyoops.velox.desktop`), so you sign in again and set your preferences again. Downloaded songs from the old version are not carried over.
- **macOS:** Apple Silicon only. The app isn't notarized: on first launch, open System Settings → Privacy & Security and click "Open Anyway" (Homebrew `brew install --cask velox` does this for you).
- The project moved to [github.com/oh-my-oops/Velox](https://github.com/oh-my-oops/Velox). The Docker image is now also on GitHub: `ghcr.io/oh-my-oops/velox` (same image as `doublefeel/velox`, which keeps getting updates).

### Added

- **Scan local network:** the sign-in screen on Android, desktop and web lists the Velox servers on your Wi-Fi with their version. Pick one instead of typing an address.
- **Two-step sign-in:** choose the server first, then sign in to your account. "Change" takes you back to the server step.
- **Google TV:**
  - Posters and backdrops everywhere; cards without a picture show their title.
  - Press Down in the player for a menu with Subtitles, Audio and Quality.
  - Series page fits on one screen, with a season picker and episode cards.
  - Continue Watching shows a progress bar, "N min remaining" and the episode ("S1E1 · Series").
  - Coming back to Home keeps the focus on the card you opened.

### Changed

- Changing quality or audio track, or seeking far ahead, now carries on from where you were instead of jumping back to the start (Android, desktop, web).
- When you prefer another audio language, Android and desktop play the original file and switch the track in the player, instead of converting the video on the server.
- Better movie and episode matching from file names: titles with "ViE", "SubViE", edition tags, two years ("Blade Runner 2049 2017"), "aka" names and episodes without a season ("E03", "Tap29") are now recognised.

### Fixed

- Videos no longer freeze or loop when you resume near the end, and players now see the real end of the movie.
- Movies with "DD5.1x264" in the file name were matched as episode 264 of a series.
- On desktop, resuming a converted (HLS) video started up to 5 seconds late.
- Google TV: Back no longer traps you in the player (it hides the controls first, then leaves), the clock in the player moves again, progress is saved while you watch, and the focused button on the sign-in screen is no longer cut off.
- New music in a folder whose name starts like another library's folder (`/media3` next to `/media`) could be added to the wrong library.

### Removed

- The Ophim source: its website has shut down, so its movies could no longer play.

### Notes

- Server: update the server to get the playback fixes and the server version in "Scan local network". Older apps keep working with the new server.

## v0.2.0 [2026-10-06]

32 commits since v0.1.9 (`a04b434` … `8eed7a0`) — 582 files, ~42.9k lines added, ~1.6k removed. Highlights: a Music library on the server, web, Android and desktop (synced lyrics, lossless playback, Audio Lab, offline downloads), one response envelope with module error codes shown in the app language, per-user library access, password reset, and one Movies & TV tab on phones. **Mandatory Android update.**

### Added

#### Music (`a04b434`, `14aed43`, `5075a28`, `52cb044`, `5931646`) — primary feature

**Backend**
- Music libraries (type `music`): the scanner reads tags and covers into their own tables (migration `050_music_library`). Artist and album info come from MusicBrainz and TheAudioDB; lyrics are embedded or looked up on LRCLIB.
- `/api/music/*`: albums, artists and tracks (filters `library_id`, `album_id`, `artist_id`, `search`, `quality=lossless|hires`, `sort`; paged), lyrics, playlists (create, rename, add, reorder, remove), `POST /api/music/stream-key` for `<audio>` URLs, and `GET /api/music/tracks/{id}/stream` with Range support (`?format=flac` serves a FLAC copy).
- Listening history: `POST /api/music/tracks/{id}/plays` and `DELETE /api/music/plays` (migration `053_music_plays`). A repeat of the same song within 30 s is dropped. Tracks sort by recently and most played, and album/playlist detail carries the user's play count per track.
- ReplayGain: tags are read on scan, and a background job measures the loudness of tracks without them (migration `054_music_replaygain`).
- Headphone EQ: `GET /api/music/autoeq` and `/api/music/autoeq/profile` read the AutoEQ profiles (`pkg/autoeq`).
- A failed online lyrics lookup answers `502 MUSIC:10012` instead of "no lyrics", and is retried on the next request.

**Webapp**
- Music workspace: Your library on the left; the playing song, its lyrics, the artist and the queue on the right; a slide-up full-screen player; album, artist and playlist pages tinted by their cover; All, Songs, Albums, Artists, Playlists and History tabs. Narrow windows drop the side panels and float the mini player above the tab bar.
- Lossless/Hi-Res filter, format badge and signal path, sleep timer, listening history, ReplayGain, Audio Lab (10-band EQ, AutoEQ headphone profiles, crossfeed, balance, mono), crossfade, and a failed lyrics lookup shown with Retry.

**Android**
- Music screens for phones and tablets: a mini player and Now Playing with lyrics, queue and Sound panels; Android Auto browsing.
- The same audio features as the web; Audio Lab is kept per output device, and crossfade runs two players.
- Offline downloads of albums, playlists and songs for the signed-in user only. When the server can't be reached at launch, the app opens Downloads.

**Desktop**
- Downloads to the app's data folder, played through a small server on 127.0.0.1 with a random token (WebKitGTK plays media only over http(s)). The Downloaded tab lists them, and the app opens it when the server can't be reached at launch.
- Audio Lab settings are kept per output device (PulseAudio/PipeWire sink and port, CoreAudio device, Windows default endpoint), and the signal path names the device.

#### Per-user library access (`a04b434`)
- `GET` / `PUT /api/users/{id}/library-access`, edited under Settings → Users → Edit on the web. The API hides the libraries a user can't access on every route (about 40, covered by `cmd/server/library_access_test.go`).
- Migration `052_grant_existing_library_access` gives every existing user every library, so nobody loses access on upgrade.

#### Password reset (`5d48c96`)
- An admin sets a new password for another user under Settings → Users → Edit (web and Android), through `PUT /api/users/{id}/password`. That user is signed out on every device.
- `velox reset-password <username>` prints a new random password for a locked-out admin; it also works through `docker exec`.
- The sign-in pages (web, desktop, Android phone and TV) get a "Forgot password?" link that explains both.

#### Error text in the app language (`5e28239`, `ae1b05e`, `566c0d1`)
- 103 module error codes with English and Vietnamese text: `errors.json` on the web, `strings_errors.xml` on Android. Screens show the translated text for a code, else the server's message.

### Changed

#### API response envelope (`fb9fbc3`, `32e8abb`, `4bf24b0`, `2f66583`, `26be9d4`, `0380b86`, `49b1f37`, `687569b`)
- Success responses carry `statusCode`. Paged lists add a `pagination` block and accept `page` / `pageSize` next to the old `limit` / `offset`.
- Every handler and middleware (401/403/404/500 and panics) answers errors as `{"error", "errorCode": "MODULE:NNNNN", "statusCode"}`. Errors that aren't `AppError`s are logged and hidden behind a 500.

#### One Movies & TV tab on phones (`ac60105`, `15f0db8`)
- Android: Movies and Series are one bottom tab with a Movies | Series switch in the top bar. The tab keeps the last choice and each grid's scroll position, and Home's Movies and Series buttons open the matching one. Tab labels shrink to fit a narrow phone.
- Web below 1024 px: one "Movies & TV" tab ("Phim" in Vietnamese) and a Movies | Series switch on both pages. The desktop nav keeps both links.

### Fixed
- Cloud credential errors answer 424, not 401, so web and Android no longer loop on refreshing the session (`d882f14`). A Live TV source's and TMDb's 401 pass on as 502 (`0a094ea`, `1df35ab`).
- `page=2&pageSize=1000` on a list capped at 500 skipped items 500–999 (`3f975a7`).
- A refresh with an unknown token answered 500 instead of 401; Android sign-in and change-password showed raw JSON (`a04b434`).
- Every write to `user_preferences` failed, because `last_live_channel_id` referenced a table that never existed (migration `051_fix_last_live_channel_fk`).

### Notes
- **Mandatory Android update:** migration `055_seed_version_020` adds the `app_versions` row 0.2.0 / 200 with `is_mandatory=1`.
- versionCode 200 is above the 0.1.9-beta2 test build (110), so devices still on beta2 update too.
- The desktop apps are 0.2.0 as well. This release carries the Linux AppImage, deb and rpm and the Windows installer.
- Tooling: the test catalog `docs/automation-tests.md` (W1–W22, J01–J21, D1–D13), Android journeys and a wireless install script, desktop e2e, the golangci-lint v2 config (`68d6759`), and the design kit with the music mockups (`e7479c7`).

## v0.1.9 [2026-10-04]

8 commits since v0.1.8 (`880734f`, `f84bb61`, `62fd86d`, `8308e61`, `4a527dd`, `96114d6`, `b6b0298`, `a94c8b8`) — 211 files, ~17.8k LOC (6.3k of it `desktop/src-tauri/Cargo.lock`). Highlights: user subtitle upload (private or shared) on web + Android, a native desktop app for macOS, Linux and Windows that direct-plays HDR and Dolby Vision, subtitle search by title.

### Added

#### User subtitle upload (`4a527dd`, `96114d6`) — primary feature

**Backend**
- `POST /api/media/{id}/subtitles/upload` (multipart, any signed-in user): `.srt` or `.vtt`, max 2 MB, at most 5 uploads per user per media file. Stored under random file names in a directory of its own.
- `pkg/subtitle/encoding.go`: uploads are converted to UTF-8 (UTF-8/UTF-16 BOM, Windows-1258 Vietnamese, Windows-1252) and NFC-normalised. A file whose encoding can't be worked out, or that contains binary data, is rejected with a message the UI shows as-is.
- Migrations:
  - `047_subtitle_uploads`: `subtitles.uploaded_by` (FK → `users`, `ON DELETE CASCADE`) + `created_at`.
  - `048_subtitle_sharing`: `subtitles.is_shared`.
- Visibility:
  - System subtitle (`uploaded_by IS NULL`: embedded, scanned, provider-downloaded) → everyone.
  - Private upload → only its uploader. Admins included; there is no admin bypass.
  - Shared upload → everyone.
  - Enforced in all four paths that hand a subtitle to a user: subtitle list, playback info, subtitle content, translate. Someone else's private upload reads as 404.
- Translations inherit `uploaded_by` + `is_shared` from their source. Background auto-translate and auto-download only take system subtitles as input.
- `DELETE /api/subtitles/{id}` is no longer admin-only: users delete their own uploads; admins can also delete system and shared subtitles, never another user's private upload.
- Playback info marks each track with `is_own_upload`.
- Deleting a user removes their uploaded files from disk before the cascade drops the rows (`AuthService.SetUserDataCleanup`).

**Webapp**
- `SubtitleUploadModal` (language, title, "share with everyone") and `SubtitleManagerModal` (delete your own uploads), reachable from `SubtitlePicker`, `MediaDetailPage`, `EpisodeCard` and `WatchPage`. vi/en strings.

**Android**
- `SubtitleUploadDialog`, `SubtitleManagerDialog`, `SubtitleActionsViewModel`, `SubtitleFileReader`. Upload from the media and series detail screens, and from the player's subtitle menu.

#### Desktop app — macOS, Linux, Windows (`62fd86d`, `8308e61`, `b6b0298`)

Tauri 2 + libmpv client that pairs with a Velox server and direct-plays what browsers can't: HEVC, HDR10, HLG, Dolby Vision, TrueHD/DTS, MKV.

**Desktop (`desktop/`)**
- The video is drawn natively under a transparent webview: NSOpenGLView (macOS), GtkGLArea (Linux), a D3D11 child window (Windows).
- Dolby Vision Profile 5 is reshaped on the client, so the NAS doesn't tonemap it for this app. macOS and Linux link libmpv against jellyfin-ffmpeg and run its `tonemapx` filter on the CPU; Windows uses mpv's gpu-next renderer on the GPU.
- Onboarding page to pair with a server URL, `velox://` deep links, native menu on macOS, Desktop section in Settings (libmpv/FFmpeg/libplacebo versions, hardware decoders, config and log folders).
- HLS pre-warm waits for the first segment before mpv opens a transcoded stream, and gives up at once on an HTTP error.
- Installers:
  - macOS `.dmg` (`scripts/bundle-mac-libs.sh`).
  - Linux `.deb` / `.rpm` / `.AppImage`, built in Ubuntu 22.04 so they run on glibc 2.35+ (`scripts/build-linux.sh`). Tested on Ubuntu 22.04/24.04, Debian 12/13, Fedora 42/43.
  - Windows NSIS `.exe`, cross-compiled from Linux with cargo-xwin (`scripts/build-windows.sh`). Tested on NVIDIA and AMD integrated graphics.
- Velox "V" icon set for every platform.

**Backend**
- `VeloxDesktop` device profile, picked from the `VeloxDesktop/<ver>` User-Agent: all common video/audio codecs and containers, no resolution or bitrate cap, HDR + Dolby Vision.
- `WaitForSegment` waits until a playlist lists its first segment (`#EXTINF`), so players never get a header-only playlist ("no streams").

**Webapp**
- `PlatformAdapter` (web vs desktop) picked at startup. The player is split into `WebPlayer` (hls.js) and `DesktopPlayer` (libmpv through Tauri).

#### Subtitle search by title (`4a527dd`)
- `GET /api/media/{id}/subtitles/search?q=`: a typed title replaces the query built from metadata and drops the IMDb/TMDb/season filters, which providers rank above free text. Providers without free-text search (the legacy OpenSubtitles API, BSPlayer) sit those searches out.
- Search box in the webapp and Android subtitle search dialogs; empty matches on the file name as before.

#### Tooling (`f84bb61`)
- `/release` skill (`.claude/skills/release/SKILL.md`): the steps and checks for cutting a release.

### Changed
- App version `0.1.9` (`versionCode=109`), seeded as **non-mandatory** in `app_versions`: the new endpoints and fields are additive and older clients keep working.
- Dolby Vision Profile 5 is direct-played only by clients whose profile sets the new `SupportsDolbyVision` flag (Android native, desktop). Every other client gets it tonemapped on the server — before, any HDR-capable client got the untouched DV stream.
- `VELOX_CORS_ORIGIN` takes a comma-separated list; the server echoes the matching origin. The defaults add `tauri://localhost` and `http://tauri.localhost`.
- Behind the bundled nginx, the activity log and sessions record the real client IP (`X-Real-IP` / `X-Forwarded-For`, trusted from private ranges only), and stream URLs keep the public port (`X-Forwarded-Host` / `X-Forwarded-Port`).
- Playback decisions estimate 4K ultrawide sources (e.g. 3840×1600) at the 4K bitrate (25 Mbps) instead of the 1080p one (8 Mbps).
- VAAPI HDR tonemap detection runs a real 1080p `h264_vaapi` encode, catching Intel drivers that passed the old trivial probe but failed real transcodes; those fall back to software `tonemapx`.

### Fixed
- Backend: `PATCH` profile preferences merges the body onto the stored values instead of blanking every column the body leaves out.
- Backend: Ophim list responses decode `status` as a bool and the message from `msg`; every list request failed before.
- Webapp: the app no longer stops at "Failed to initialize Velox" without internet — the Google Fonts `@import` failed the whole stylesheet; the font is now a `<link>` in `index.html` (`a94c8b8`).
- Webapp: signing out from the profile page revokes the refresh token on the server and clears the React Query cache, so the next user on that browser tab can't be served cached data.
- Webapp: the user library-access mutation sends the full list of library IDs; the endpoint replaces the list, so sending one ID revoked access to the others.
- Webapp: the A–Z index highlights the current letter once the list loads, and the Favorites page wires it with the props it takes.
- Android: the Sign Out button on the profile screen works (it was a no-op).
- Android: `assembleRelease` no longer crashes in the `NullSafeMutableLiveData` lint detector, which had made `scripts/release.sh` ship a stale APK (`880734f`).
- Build: pnpm overrides moved to `pnpm-workspace.yaml`; pnpm 10 ignores them in `package.json`, which broke `pnpm install --frozen-lockfile` on a clean checkout.

### Notes
- Android devices with the `0.1.9-beta2` test build (`versionCode=110`) must uninstall it before installing `0.1.9` (`109`); Android refuses a lower versionCode.
- Desktop installers attached to this release: Linux `.deb` / `.rpm` / `.AppImage` and the Windows `.exe`. They are not code-signed, so Windows SmartScreen warns on first launch.
- Desktop, not verified yet: keyboard/mouse input and fullscreen on Windows, Linux on NVIDIA, HDR output to an HDR display. Linux without a GPU (VMs, llvmpipe) can show black video.
- Desktop known issue: when a `velox://` link switches to another title, the watch page can keep the previous title's error overlay and duration.

## v0.1.8 [2026-04-28]

5 commits since v0.1.7 (`dbe76cf`, `cee3ef0`, `de43089`, `18a86e4`, `4cacbbc`) — 184 files, ~22k LOC. Highlights: Live TV / IPTV across all platforms, NAS download + delete pipeline, Android TV launcher, first comprehensive backend test pass, design tokens v2.

### Added

#### Live TV / IPTV (`cee3ef0`) — primary feature

**Backend**
- Migrations 040–045 add the IPTV schema:
  - `040_live_tv`: `live_playlists` (M3U source URL + headers), `live_channels` (tvg-id, tvg-logo, group-title, hidden flag, manual EPG URL), `live_programs` (mock EPG store).
  - `041_add_epg_url`: per-channel optional XMLTV URL override.
  - `042_user_preferences_last_channel_id`: last-watched channel per user.
  - `043_live_channels_hidden`: admin can hide channels from listings.
  - `044_live_channel_headers`: per-channel custom HTTP headers (User-Agent, Origin, Referer) for upstream fetches.
  - `045_user_live_channel_data`: per-user recently-watched (`user_id`, `channel_id`, `play_count`, `last_watched_at`), indexed by `(user_id, last_watched_at DESC)`.
- `internal/service/m3uparser/parser.go` — `#EXTM3U` / `#EXTINF` parser with `tvg-id`, `tvg-logo`, `group-title` extraction.
- `internal/service/livetv_service.go` + `internal/repository/livetv_repo.go` — playlist CRUD, channel listing, EPG (mock until XMLTV parser lands), recently-watched listing.
- `internal/handler/livetv_handler.go` + `internal/handler/livetv_proxy.go` — HTTP routes and HMAC-signed upstream HLS proxy.
- New endpoints (all under `/api/livetv`):
  - `GET /groups`, `GET /channels`, `GET /channels/{id}`, `GET /channels/{id}/epg`
  - `GET /channels/recent?limit=N` — authenticated user's recently-watched
  - `POST /channels/{id}/toggle-hidden` (admin only)
  - `GET /livetv/stream/{id}` — accepts `?token=<jwt>` for native players that can't attach `Authorization` headers per HLS segment
- Stream entry bumps `user_live_channel_data` with a 5-minute in-memory cooldown per `(user, channel)` to keep HLS segment re-requests and rapid channel-surfing from inflating `play_count`.

**Webapp**
- Pages: `LiveTvPage` (channel grid + EPG sidebar) and `WatchLivePage` (full-screen HLS player + collapsible channel sidebar).
- Components: `components/livetv/CategoryPills`, `ChannelCard`, `EpgTimeline`, `LiveTVPlayer`.
- State: `hooks/stores/useLiveTV.ts` (Zustand) + React Query keys.
- Settings: new `LiveTvSection.tsx` for playlist add/refresh and channel visibility toggle.
- Navigation: Navbar / Sidebar / `MobileTabBar` add a Live TV entry with a `LivePulseDot` indicator. `Layout` swaps desktop sidebar for `MobileTabBar` on small screens.
- Design tokens (`index.css`): `ink-0/50/100/200/300/400`, `fog-400/500/600/700/800`, `crimson-500/600`, `shadow-card`, `shadow-pop`. Consumed by every new Live TV surface and the refreshed `Navbar` / `Logo` / `Layout`.
- "Recently Watched Channels" row on `HomePage`.

**Android (phone + TV)**
- New layers under `data/` and `domain/livetv` (DTOs, models, `LiveTvRepository{,Impl}`).
- ViewModels: `LiveTvViewModel`, `LiveTvPlayerViewModel`. Both inject `AuthManager` and expose `streamUrl(channelId)` that URL-encodes the JWT into `?token=` (Jellyfin-style — Media3 `DefaultHttpDataSource` can't attach Authorization headers per HLS segment).
- Screens: `LiveTvScreen`, `LiveTvPlayerScreen` (phone), `TvLiveTvScreen` (TV).
- Components: `LivePulseDot`, `LiveTvChannelCard`, `LiveTvEpgTimeline`, `LiveTvMiniPlayer` (now takes a fully-formed `streamUrl: String`, not a `baseUrl`).
- Bottom tab bar gains a Live TV tab with the pulsing dot.
- `HomeViewModel` injects `LiveTvRepository` and collects `getLiveTvRecentChannels(20).firstOrNull()`; both `HomeScreen` and `TvHomeScreen` render the recent-channels carousel and navigate to `livetv_player/{channelId}`.

#### NAS download pipeline + Android TV baseline (`dbe76cf`)

**Backend**
- `internal/service/download.go`: atomic Cloud-to-NAS downloader via `DownloadService` with task deduplication and error propagation (no more silent partials).
- `internal/handler/download.go`: `POST /api/media/{id}/download` and `POST /api/series/{id}/download` brought into the strict `respondJSON` contract.
- `OphimScanner` API now surfaces upstream errors instead of swallowing them.

**Android**
- `TvMainActivity` (LEANBACK_LAUNCHER) + `presentation/tv/` (TvAppNavigation, `TvNavigationDrawer` with auth-state injection, `TvHomeScreen`, `TvMediaDetailScreen`, `TvSeriesDetailScreen`).
- Universal APK keeps phone + TV in one binary (`uses-feature leanback/touchscreen required="false"`).
- Plans: `plans/.../ophim-provider/`, `plans/.../android-tv/`.

**Webapp fixes** (rolled into `dbe76cf`)
- Premature toast rendering on `MediaDetailPage` and `EpisodeCard` resolved.
- "Download to NAS" series-level button visibility now matches the per-episode rule on `SeriesDetailPage`.
- Duplicate API data loads removed from several Compose `LaunchedEffect` hooks on TV screens.

#### Delete-from-NAS + Episode hydration (`de43089`)

**Backend**
- `DELETE /api/media/{id}/download` (admin) — removes the local file and drops the matching `media_files` row. `DownloadService.DeleteDownloadedFile` is path-safe: only files under `outputDir` are touched, anything matching `cloud://` / `fshare://` is skipped.
- `DELETE /api/series/{id}/download` (admin) — iterates episodes and deletes whichever already have a local copy.
- `SeriesService.GetByID` now hydrates `Episode.MediaFiles` via `MediaFileRepo`, so callers can decide download vs. delete per episode.
- `downloadM3U8` switched to `ffmpegbin.FFmpeg()` for the resolved binary path (matches the rest of the codebase, no more bare `"ffmpeg"`).

**Webapp**
- Hooks: `useRemoveDownloadFromNas` and `useRemoveSeriesDownloadFromNas` (`packages/shared/hooks/media/useMetadataOps.ts`).
- `EpisodeCard` / `MediaDetailPage` / `SeriesDetailPage` now flip between "Download to NAS" and "Delete local download" based on `Episode.media_files` hydration. Confirm dialog + `Toast.error(message, detail)` (Toast gains an optional secondary line).
- `ContinueWatchingCard`: when `duration === 0`, show "watched X minutes" instead of "Y minutes remaining".
- `WatchPage`: clamp `remainingTime` to `>= 0` (defensive against drag overshoot).

**Android (phone + TV)**
- `VeloxApi`: `POST` and `DELETE` for `/api/{media,series}/{id}/download`.
- `MediaRepository{,Impl}`: `startDownload` / `deleteDownload` (+ series variants).
- `EpisodeDto.media_files`: lets the UI detect downloaded vs cloud-only.
- `MediaDetailScreen`, `SeriesDetailScreen`, `TvMediaDetailScreen`, `TvSeriesDetailScreen`: Download / Delete buttons with snackbar progress. ViewModels expose `downloadMedia` / `deleteDownload` (+ per-series variants).

#### Backend test coverage (`18a86e4`) — first broad pass
- 29 new `*_test.go` files spanning every layer:
  - **handler**: `fs`, `health`, `respond`, `settings`
  - **model**: `series`
  - **playback**: `playback`
  - **repository**: `media_file`, `pretranscode`, `series`
  - **service**: `activity`, `admin`, `browse`, `download`, `media`, `scheduler`, `settings`, `stream`
  - **storage**: `image`
  - **transcoder**: `encoding`, `hls`
  - **pkg**: `fanart`, `ffmpegbin`, `ffprobe`, `nfo`, `omdb`, `opensubs`, `subprovider`, `thetvdb`, `tmdb`
- Bundled refactor: `SettingsServiceInterface` extracted from `SettingsHandler` so handler tests can mock the settings service. Bundled here (not its own commit) because it was extracted *only* for testability.
- `go test ./...` green.

#### Documentation (`4cacbbc`)
- `AGENTS.md` + `GEMINI.md`: shared agent collaboration guidelines for the repo.
- `CLAUDE.md`: +66 lines of behavioral rules — *think before coding*, *simplicity first*, *surgical changes*, *goal-driven execution*.
- `docs/DESIGN_SYSTEM_V2.md`: ink/fog/crimson token spec (the source-of-truth for the new Live TV palette).
- `plans/260418-0847-shoko-integration/`: 5-phase plan for Shoko + AniList anime metadata integration.
- `.brain/{brain.json,session_log.txt}`: project-memory refresh; stale `handover.md` removed.

### Changed
- App version bumped to `0.1.8` (`versionCode=108`); seeded as **non-mandatory** in `app_versions` — IPTV and NAS-delete are additive APIs and older clients keep working.
- Backend `const version` corrected from a stale `velox v0.1.1` to `velox v0.1.8` (the constant had drifted behind release tags since v0.1.1).
- `LiveTvMiniPlayer` API tightened — takes a fully-formed `streamUrl: String` instead of a `baseUrl`, so callers consistently route through `viewModel.streamUrl(channelId)`.

### Fixed
- Android: Live TV ExoPlayer no longer 401s hitting `/livetv/stream/{id}` — the URL now ships `?token=<urlencoded JWT>` (auth middleware already accepted `token` as a query param before falling back to the JWT header).
- Android: Screen no longer auto-dims during Live TV playback — `PlayerView.keepScreenOn` bound to `!isPaused` in the `update` block, matching the main `VideoPlayer` pattern.
- Android: Lingering `MediaSession` notification when leaving Live TV — `PlaybackManager.releasePlayer()` now explicitly calls `stopService(VeloxPlaybackService)`. Previously the service kept running with a stale player reference.
- Webapp: Premature toast rendering on `MediaDetailPage` / `EpisodeCard` (rolled in via `dbe76cf`).
- Webapp: Duplicate "Download to NAS" series-level button now hidden when no episode is cloud-backed.
- Webapp: Duplicate API loads in several Compose `LaunchedEffect` hooks on TV screens removed (`dbe76cf`).
- Webapp: Tablet portrait (e.g. 1600×2560) no longer crams Vietnamese nav labels into the top bar. Bottom-tab breakpoint moved from `md` to `lg`, so anything below 1024 CSS px now uses `MobileTabBar` (matching the mobile UX) and the top bar only shows logo + bell + search + avatar. Layout's bottom-padding stays at `pb-28` at md (was `pb-16`) to leave room for the bottom nav. Defensive `whitespace-nowrap` added to top-bar links for narrow lg viewports.

### Notes
- Confirmed single universal APK continues to serve phone + TV (`MainActivity` LAUNCHER + `TvMainActivity` LEANBACK_LAUNCHER, `uses-feature leanback/touchscreen required="false"`). No separate TV build.
- **XMLTV parser** for exact EPG schedule data still pending — backend currently returns mock EPG until a cron task is wired up to populate `live_programs`.
- **Optional HLS reverse-proxy** for IPTV web CORS deferred — native apps don't hit CORS, only the webapp would benefit; not worth the NAS CPU cost vs the lightweight-core vision.
- Repo-root junk (`filter_m3u*.py`, `*.m3u`, `screenshot/`, `.scratch/`, `Velox Dashboard.html`) intentionally left unstaged — pending `.gitignore` entries in a follow-up Chore commit.

## v0.1.7 [2026-04-19]
### Added
- Backend: Full cloud storage foundation with provider registry, encrypted credentials, FShare driver, cloud library linking, cloud scanner, provider refresh service, stream URL resolver, and storage-provider admin APIs.
- Backend: Cloud subtitle extraction — `ProbeAndUpdateCloudMetadata` now persists embedded subtitles (was audio tracks only). Cloud files get full ffprobe data (codec, resolution, audio tracks, subtitles) during scan.
- Backend: `POST /api/media/{id}/cloud-probe` admin endpoint for on-demand cloud file probing.
- Backend: `cloud-media-probe` scheduled task (6h interval) — backfills unprobed cloud files with metadata sequentially to avoid FShare rate limiting.
- Backend: AniList metadata integration with OAuth helper flow and backend wiring for anime matching.
- Backend: HLS V2 session filenames and session keys now include `audioTrackId`, with parser round-trip tests for playlist and segment filenames.
- Backend: Metadata fallback — when TMDb movie search fails, automatically tries TV series search. Matches BBC documentaries and similar content that only exist as TV series on TMDb.
- Backend: `ListUnprobedCloud` repository method for querying cloud files missing video codec data.
- Backend: `hdr_resolve.go` — cloud-aware HDR detection using persisted DB fields instead of re-probing with ffprobe.
- Backend: `ffprobe` context-aware variants (`IsHDRLikeCtx`, `NeedsHDRColorMetadataFallbackCtx`, `GetDVProfileCtx`) for proper timeout/cancellation on network-backed files.
- Backend: Migration 035 stores HDR / Dolby Vision metadata for media files, and scanner extraction now persists HDR / DV details from ffprobe during scan.
- Backend: VAAPI + NVENC Vulkan hardware HDR tonemap path added for supported transcode flows.
- Webapp: New Storage settings UI for adding, refreshing, validating, and linking cloud providers to libraries.
- Webapp: "Extract cloud subtitles" button in movie detail ActionMenu (admin only, cloud media only).
- Webapp: AniList Connect link + clipboard paste button in Settings → Metadata.
- Webapp: HLS audio picker now tracks exact track ID and avoids unnecessary HLS re-initialization when the resolved stream URL has not changed.
- Android: Updated cloud playback URL handling with `CloudUrlRefreshInterceptor` for expired CDN links.
- Android: "Extract cloud subtitles" button in movie detail ActionMenu (admin only, cloud media only).
- Android: AniList Connect link + clipboard paste button in Settings → Metadata provider cards.
- Android: Pull-to-refresh on Home, Media Detail, and Series Detail screens using `PullToRefreshBox` and explicit `isRefreshing` state.
- Dockerfile: Added `sqlite3` CLI for production DB inspection.

### Changed
- Backend: Stream sessions now resolve cloud playback URLs lazily at FFmpeg start/restart instead of capturing a single resolved URL when the session is created.
- Backend: Exact audio-track HLS selection is now preserved across playback info, HLS master, and transcoder session keys.
- Backend: `GenerateHLSWithAudio` keeps using the multi-output path even for a single selected track so the chosen stream index is respected.
- Backend: `cloud-media-probe` scheduled task is throttled with a 3-second probe delay and stops the run immediately on rate-limit errors.
- Android: HLS audio switching now rebuilds the playback URL with `at={trackId}` instead of relying only on preferred audio language.
- Android: App version bumped to `0.1.7` (`versionCode=107`) to match the seeded mandatory update record.

### Fixed
- Backend: File verifier no longer marks cloud files (`fshare://...`) as missing — `fileExists()` skips `os.Stat` for cloud paths.
- Backend: Pretranscode worker skips cloud files early instead of spamming ffprobe HDR probe failures.
- Backend: `SubtitleService.ServeContent` and `TranslateSubtitle` now resolve cloud paths to HTTP URLs before calling FFmpeg.
- Backend: Cloud probe audio/subtitle persistence wrapped in transaction to prevent intermediate empty state.
- Backend: `ParseCloudPath("fshare://")` returns `ok=false` for empty native IDs.
- Backend: Scheduled task pagination uses offset-0 strategy to avoid skipping files after successful probes.
- Backend: Centralized cloud path detection through `scanner.IsCloudPath()` across all services.
- Backend: Fixed HLS V2 parser mismatch after `_at{audioTrackId}` was added to filenames. This removes the bogus `MaxHeight=1` parsing path that caused VAAPI `Hardware does not support scaling to size 2x1`.
- Backend: HLS playlist query rewriting now also covers `#EXT-X-MAP`, `#EXT-X-KEY`, and `#EXT-X-I-FRAME-STREAM-INF` URIs.
- Android: Fullscreen rotation fix — unwrap `ContextWrapper` chain to find Activity, use `SENSOR_LANDSCAPE` + force-portrait-then-release for reliable orientation toggle.
- Android: Restored missing Settings screens and `SystemAdminViewModel` integration needed for the expanded admin/settings surface.

### Security
- Backend: Storage provider credentials are encrypted at rest with AES-256-GCM and support external secret override via `VELOX_CLOUD_SECRET`.
- Cloud resolver injected into `SubtitleService` — embedded subtitle extraction from cloud files no longer leaks raw `fshare://` paths to FFmpeg.

## [2026-04-17]
### Added
- Backend: Plan W — Cloud Storage Integration. New `internal/cloudstorage` package introduces a driver-based abstraction (`Provider`, `Driver`, `PasswordAuthDriver`, `OAuthDriver`) so future Google Drive / OneDrive support plugs in without touching scanner or stream handler.
- Backend: Fshare driver (`internal/cloudstorage/drivers/fshare`) wrapping `pkg/fshare` with URL parsing (`/folder/<linkcode>`, `/file/<linkcode>`), typed error mapping, and account-info → AccountInfo translation.
- Backend: Migration 036 `storage_providers` table (1 row = 1 cloud account, shared across libraries) with AES-256-GCM encrypted credentials.
- Backend: Migration 037 extends `libraries` with `storage_provider_id` + `source_url` columns (null = local filesystem, zero regression).
- Backend: `pkg/crypto` AES-256-GCM helper for at-rest encryption with `LoadOrGenerateKey` — self-generates `{DataDir}/cloud_secret.key` on first boot (0600 perms). `VELOX_CLOUD_SECRET` env overrides for users who prefer external secret management. Cloud feature is always on (no flag).
- Backend: `CloudWalker` scanner (provider-agnostic BFS) writing `media_files.path = {provider_type}://{native_id}`.
- Backend: Stream URL handler (`/api/stream/{id}/url`) dispatches by library — cloud libraries return direct CDN URL + `provider_type` + `direct_cdn:true`; local libraries keep the existing `api_key` flow.
- Backend: Storage provider admin API — `GET /api/admin/cloud/drivers`, `GET|POST /api/admin/cloud/providers`, `DELETE|POST-refresh|POST-validate-url` on `{id}`.
- Backend: `ProviderRefreshService` scheduled every 5 min (fshare TTL ~30 min). Polymorphic by auth flow: password-auth re-logs in, OAuth refreshes token.
- Webapp: `Settings → Storage` new section to add/refresh/delete cloud storage providers (fshare today, future drivers from driver registry).
- Webapp: `Settings → Libraries` source picker — local filesystem vs cloud storage with folder URL paste.
- Android: Updated `StreamUrlResponse` DTO with `provider_type` + `direct_cdn`. New `CloudUrlRefreshInterceptor` reactively refreshes expired fshare CDN URLs on 403/404 (max 2 retries per media).

### Security
- Stored fshare passwords encrypted at rest with AES-256-GCM. Key is auto-generated on first boot into `{DataDir}/cloud_secret.key` (0600 perms) unless `VELOX_CLOUD_SECRET` is explicitly set.

## [2026-04-16]
### Added
- Android App: Implement zero-restart dynamic Locale switching (i18n). Switching languages directly overrides Compose's `ConfigurationContext` while keeping `Activity` inheritance intact via an overridden `ContextWrapper`.
- Android App: AlertDialog notification advising users when an application restart is required for deep-seated locale changes.

### Changed
- Webapp & Android App: Complete all outstanding UI text bindings to the multi-language string definitions.
- Android: Decoupled Android `UserProfileViewModel` app language saving logic to persist globally inside `AuthManager` DataStore for instant updates.
- Android: Added baseline `detekt.yml` static analysis rules and `.editorconfig` formatting rules with ktlint overrides for relaxed Compose UI constraints.

### Fixed
- Android: Syntactical escaping errors across all Compose XML String Resource mappings.

## [2026-04-15]
### Added
- Backend: Responsive image system with typed TMDb path wrappers (`Poster`/`Backdrop`/`Still`/`Logo`/`Profile`) routed through `/api/images/tmdb/{type}/{path}` with per-type size buckets.
- Backend: `ImageResource` struct carrying `srcset`, aspect ratio, width/height and blurhash placeholder across media/series/playback/common payloads.
- Backend: Blurhash service with scan + force-scan backfill integration. New migrations `033_self_describing_image_paths` + `034_image_metadata` table.
- Webapp: `ResponsiveImage` component using `<picture srcset>` with `react-blurhash` LQIP placeholder for smoother image loading.
- Shared: `ImageResource` TypeScript type replacing legacy string image fields across all shared contracts.

### Changed
- Backend: `SearchSeries` N+1 query batched to single `GetBatch`; Still kind fixed in NextUp attach; ProfilePath wired for Person and User avatar.
- Webapp: Removed legacy string image fields — all consumers now read from `ImageResource`.
- Docs: Split `development-rules.md` into per-platform files (`development-rules-backend.md`, `development-rules-webapp.md`, `development-rules-mobile.md`) + shared conventions index. `CLAUDE.md` updated to reference the new layout.

### Fixed
- Backend: Indexed LLM subtitle response validation — enforce expected count, reject duplicate and negative indexes. Prevents silent cue corruption where extra items would overwrite cues of the next batch via `cues[b.start+j].Text = t`, duplicate indexes collapsed the list, and negative indexes were swallowed during reconstruction.

## [2026-04-14]
### Changed
- Android App: Massive Clean Architecture refactor. Componentized `SettingsScreen.kt` (3600+ lines) into 17 isolated section files.
- Android App: Decoupled `SettingsViewModel` from direct network calls by generating `SettingsRepository` with 92 abstract interface methods.
- Android App: Extracted logic from `SettingsViewModel` God Object into logical partitioned extension files (`SettingsViewModel_Admin.kt`, `SettingsViewModel_System.kt`).
- Android App: Full Unidirectional Data Flow decoupling for `VideoPlayer`. Converted parameters bounding it to `PlayerViewModel` into a dedicated `PlayerActions` intent interface, making the component stateless and reusable.

### Fixed
- Android App: Kotlin multi-pass verification to repair split-induced KSP parsing syntax errors across screens and repositories.

## [2026-04-13]
### Added
- Backend: Scheduled tasks API and `app_versions` database seed migration.
- Android App: Implement `AppUpdater` with `DownloadManager` for automatic in-app Android updates using `REQUEST_INSTALL_PACKAGES`.
- Webapp/Android App: Added scheduled tasks editor and status dashboard.
- Backend: Background Subtitle Auto-Translate worker that scans database and local library continuously.
- Webapp: Added Auto-Translate card inside Subtitles configuration page to toggle and select the target output languages.

### Changed
- Android App: AppVersionCard now fetches updates dynamically using `VeloxApi` and `AuthManager` tokens instead of a hardcoded HTTP connection.
- Backend: `AppVersion` Github tag parsing implementation updated to accurately calculate version codes (e.g. `v0.1.5` -> `105`).
- Webapp: Unified all HTML `<select>` elements to use a customized `Select.tsx` component matching the overall Design System dark theme.
- Backend: Enhanced AI subtitle translation system prompt to automatically deduce relative pronouns across continuous subtitle cues to maintain dialog consistency.
- Backend: Increased `MaxTokens` mapping limit up to 8192 to prevent 'no text content returned' bugs caused by truncated responses from Reasoning models (e.g. Anthropic/MiniMax `<thinking>` layers).

### Fixed
- Android App: Fixed duplicate `@Composable` annotation on `AppVersionCard` blocking Settings compilation.
- Backend/Transcoder: HDR & Dolby Vision color correctness — replaced the `zscale` tonemap chain with `tonemapx` (Jellyfin SIMD) across all encode paths (transcoder, pretranscode worker, trickplay generator). DV Profile 5 uses `IPT-PQ-C2`, not BT.2020, so the old chain produced a green/magenta shift.
- Backend/Transcoder: Force software decode for ALL HDR hwaccel paths (VideoToolbox / QSV / AMF were stripping color metadata). Scale filter now correctly ordered AFTER tonemap for HDR content.
- Backend/Transcoder: Added `NeedsServerTonemap` decision flag for DV content lacking standard color tags — browsers always tonemap on server; Android ExoPlayer direct-plays DV natively.

## [2026-04-11]
### Added
- Backend: AI subtitle translation package (`pkg/translate/ai.go`) - supports OpenAI, Gemini, and Anthropic compatible APIs.
- Backend: `aisubtest` CLI tool for testing AI subtitle translation.
- Backend: `ffprobe_hdr_test.go` for FFprobe HDR metadata testing.

### Changed
- Backend: Stream URL TTL now calculated from media file duration instead of fixed 2-hour value.
- Android App: Disable native text track rendering in ExoPlayer to prevent double subtitle rendering.
- Android App: Add release signing config with keystore for signed APK builds.

## [2026-04-10]
### Added
- Android App: Implement Skip Intro / Credits Admin Dashboard in Settings Screen.
- Android App: API integration for MarkerStats (`/api/admin/markers/stats`) and Backfill (`/api/admin/markers/backfill`).
- `.brain` folder for saving project knowledge context via AWF save-brain.

### Changed
- Android App: Refactored grid-based screens (`MoviesScreen`, `SeriesScreen`, `SearchScreen`, `BrowseScreen`, `FavoritesScreen`) to utilize responsive `GridCells.Adaptive` and aspect ratio-based flexible sizing for fluid scaling across different device screens.
- Android App: Standardized horizontal scroll components (`HomeScreen` carousels) to use fixed dp dimensions to preserve the off-screen "peek" affordance.
- Android App: Moved subjective "Auto-Skip Intro / Credits / Sponsor" toggles to the Preferences settings tab section.
- Webapp: Added boundary threshold logic for the Skip components to prevent UI flickering.
- Android App: Corrected Settings layout routing for the Admin Preferences group.

### Fixed
- Android App: Fixed gray background artifact on the application's launcher icon (`ic_launcher`) and animated splash screen.
- Webapp: Admin user management API hooks routing `/api/users` instead of `/api/admin/users`.
- Android App: Material 3 LinearProgressIndicator component was rendering an ugly stop indicator dot. Set `drawStopIndicator = {}` globally.
