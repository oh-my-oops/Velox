# Journeys

End-to-end tests for the Android app, written in plain English. They use the
[Journeys](https://developer.android.com/tools/agents/android-cli/journeys) format of
Google's Android CLI: an AI agent reads each `<action>`, drives the emulator with
`android layout`, `android screen` and `adb shell input`, and writes a pass/fail report.

## Setup

1. Install the Android CLI and its agent skill:
   ```sh
   curl -fsSL https://dl.google.com/android/cli/latest/linux_x86_64/install.sh | bash
   android skills add --agent=claude-code android-cli
   ```
2. Start an emulator and install the debug build (`./gradlew :app:installDebug`).
3. Start the test server: `android/journeys/test-server.sh <work dir>`. It prints
   `NEW_MUSIC_DIR` (used by 06), the command to run before 07, and the command
   that restarts the server with LRCLIB blocked, for 11.
4. Reset the app and grant notifications, so 01 starts from the connect screen:
   ```sh
   adb shell pm clear org.ohmyoops.velox.debug
   adb shell pm grant org.ohmyoops.velox.debug android.permission.POST_NOTIFICATIONS
   ```

## Run

Ask the agent, for example: "Use the android-cli skill to run the journeys in
android/journeys in order, with 11 last. Relaunch org.ohmyoops.velox.debug before each one."

The files are numbered because later journeys build on earlier ones: 01 signs in,
05 creates the "Road Trip" playlist that 09 uses, 07 follows 06, 12 creates the
"phoneuser" account that 20 signs in as. 11 runs last, after 20, because the server
keeps LRCLIB blocked after it. The server looks a song's lyrics up online only once,
and 18 plays "AAC Song", so before 11 also make it forget that lookup:
```sh
sqlite3 <work dir>/data/velox.db "UPDATE music_tracks SET lyrics_fetched_at = NULL WHERE title = 'AAC Song'"
```
Each journey's `<description>` lists what it needs.

The scenarios for every platform are listed in
[docs/automation-tests.md](../../docs/automation-tests.md).
