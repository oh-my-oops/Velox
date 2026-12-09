#!/bin/zsh -l
# Runs on the Mac, in a fresh export of a release tag (scripts/release-desktop.sh puts it
# there): builds the app, bundles libmpv into it and makes velox-desktop_<version>_aarch64.dmg
# at the top of the export.
# Usage: zsh -l desktop/scripts/build-mac-release.sh X.Y.Z
set -euo pipefail

VER=$1
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
APP="$ROOT/desktop/src-tauri/target/release/bundle/macos/Velox Desktop.app"
DMG="$ROOT/velox-desktop_${VER}_aarch64.dmg"

# pnpm isn't always on PATH there; corepack keeps a copy that runs with any node.
if ! command -v pnpm > /dev/null; then
  pnpm_mjs=$(ls -d "$HOME"/.cache/node/corepack/v1/pnpm/*/dist/pnpm.mjs 2> /dev/null | tail -1)
  if [[ -z $pnpm_mjs ]]; then echo "error: no pnpm on this Mac" >&2; exit 1; fi
  mkdir -p "$ROOT/.bin"
  printf '#!/bin/sh\nexec node "%s" "$@"\n' "$pnpm_mjs" > "$ROOT/.bin/pnpm"
  chmod +x "$ROOT/.bin/pnpm"
  export PATH="$ROOT/.bin:$PATH"
fi

cd "$ROOT"
pnpm install --frozen-lockfile
cd desktop
# The dmg target needs Finder, which an SSH session can't drive: the dmg is made below.
pnpm tauri build --bundles app
./scripts/bundle-mac-libs.sh
codesign --verify --deep --strict "$APP"

stage=$(mktemp -d)
cp -R "$APP" "$stage/"
ln -s /Applications "$stage/Applications"
rm -f "$DMG"
hdiutil create -volname "Velox Desktop" -srcfolder "$stage" -ov -format UDZO "$DMG" > /dev/null
rm -rf "$stage"
hdiutil verify "$DMG" > /dev/null
echo "built $DMG"
