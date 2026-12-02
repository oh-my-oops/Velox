# Desktop end-to-end tests

`e2e.py` drives the Linux build of the desktop app through
[tauri-driver](https://v2.tauri.app/develop/tests/webdriver/) (WebDriver on top of
WebKitWebDriver). It signs in, opens an album, checks that music really plays (the
`<audio>` clock moves and sound reaches the audio server), then lyrics, Next,
moving on at the end of a track, playlists and preferences. Then music downloads:
saving an album, playing it (also with the server stopped) and removing it, and
the sound settings each audio output keeps. Last, two movies that ffmpeg makes on
the host: one whose preferred audio track isn't its default (the app plays the file
and picks the track) and one in MPEG-2 that plays as HLS. Both check the resume
point, seeks and the saved progress.

`run.sh` runs it against the AppImage inside a throwaway Ubuntu 22.04 container with
a virtual display (Xvfb) and a PipeWire null sink, so nothing appears on your
screen or speakers.

## Run

1. Build the AppImage: `CONTAINER_ENGINE=podman desktop/scripts/build-linux.sh`
2. Start the test server: `android/journeys/test-server.sh <work dir>` (port 18099)
3. Run all scenarios, or some of them:
   ```sh
   CONTAINER_ENGINE=podman desktop/e2e/run.sh
   CONTAINER_ENGINE=podman desktop/e2e/run.sh d1 d2 d3
   ```

The first run also builds tauri-driver in the builder image. Each scenario saves a
screenshot in `desktop/build/e2e/out/`, next to the driver and audio logs.
Scenarios build on each other (d3 plays from the album d2 opens), so the run stops
at the first failure.

## Click check

A left click used to crash the app, and the scenarios above don't catch that.
`click-check.sh` starts the AppImage in a clean ubuntu:24.04 container, clicks and
types into the connect page, and reports whether the app is still alive. It needs
no test server. Run it before handing over a build:

```sh
CONTAINER_ENGINE=podman desktop/e2e/click-check.sh
```

The scenarios for every platform are listed in
[docs/automation-tests.md](../../docs/automation-tests.md).
