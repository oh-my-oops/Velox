#!/usr/bin/env bash
# Builds the desktop installers of a release tag and adds them to its GitHub Release:
#   macOS (dmg) on the Mac over SSH, first, so a Mac that is off fails the run early;
#   Linux (AppImage, deb, rpm) and Windows (NSIS) here, in containers.
# Then replaces the release notes with the tag's CHANGELOG section and asks the Homebrew
# tap to pick up the new version.
#
# Usage: scripts/release-desktop.sh vX.Y.Z [--dry-run]
#   --dry-run builds everything into dist-desktop/X.Y.Z/ and publishes nothing.
#
# MAC_HOST (user@host of the Mac) comes from the environment or ~/.config/velox/release.env.
# Needs Podman (or Docker with CONTAINER_ENGINE=docker) and pnpm here.
set -euo pipefail

TAG=${1:?usage: release-desktop.sh vX.Y.Z [--dry-run]}
DRY=0
if [[ ${2:-} == --dry-run ]]; then DRY=1; fi
[[ $TAG =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "error: $TAG is not a tag like v1.2.3" >&2; exit 1; }
VER=${TAG#v}

REPO=$(cd "$(dirname "$0")/.." && pwd)
cd "$REPO"
if [[ -f $HOME/.config/velox/release.env ]]; then source "$HOME/.config/velox/release.env"; fi
: "${MAC_HOST:?set MAC_HOST=user@host in ~/.config/velox/release.env}"
export CONTAINER_ENGINE=${CONTAINER_ENGINE:-podman}
export PATH=$HOME/.local/share/pnpm:$PATH
# Podman tries to notify systemd when it sees this (set under systemd units) and fails.
unset NOTIFY_SOCKET

conf_ver=$(git show "$TAG:desktop/src-tauri/tauri.conf.json" | sed -n 's/^ *"version": *"\(.*\)",*$/\1/p' | head -1)
[[ $conf_ver == "$VER" ]] || { echo "error: tauri.conf.json at $TAG says $conf_ver, not $VER" >&2; exit 1; }
[[ $(git rev-parse HEAD) == $(git rev-parse "$TAG^{commit}") ]] ||
    { echo "error: HEAD is not at $TAG; the Linux and Windows builds use the working tree" >&2; exit 1; }

OUT=$REPO/dist-desktop/$VER
rm -rf "$OUT"
mkdir -p "$OUT"

echo "▸ macOS on $MAC_HOST"
mac_dir=Desktop/source/go/Velox-release-$VER
ssh -o ConnectTimeout=15 "$MAC_HOST" "rm -rf '$mac_dir' && mkdir -p '$mac_dir'"
git archive "$TAG" | ssh "$MAC_HOST" "tar -x -C '$mac_dir'"
ssh "$MAC_HOST" "zsh -l '$mac_dir/desktop/scripts/build-mac-release.sh' $VER"
scp "$MAC_HOST:$mac_dir/velox-desktop_${VER}_aarch64.dmg" "$OUT/"
ssh "$MAC_HOST" "rm -rf '$mac_dir'"

# The web UI and the Windows build use the host's node_modules (CI starts without them).
pnpm install --frozen-lockfile

echo "▸ Linux"
bash desktop/scripts/build-linux.sh
bundle=desktop/build/linux/target/release/bundle
# Tauri names them after the product name ("Velox Desktop"); the release uses velox-desktop.
cp "$bundle/appimage/Velox Desktop_${VER}_amd64.AppImage" "$OUT/velox-desktop_${VER}_amd64.AppImage"
cp "$bundle/deb/Velox Desktop_${VER}_amd64.deb" "$OUT/velox-desktop_${VER}_amd64.deb"
cp "$bundle/rpm/Velox Desktop-${VER}-1.x86_64.rpm" "$OUT/velox-desktop-${VER}-1.x86_64.rpm"

echo "▸ Windows"
bash desktop/scripts/build-windows.sh
cp "desktop/build/windows/target/x86_64-pc-windows-msvc/release/bundle/nsis/Velox Desktop_${VER}_x64-setup.exe" \
    "$OUT/velox-desktop_${VER}_x64-setup.exe"

ls -la "$OUT"
if (( DRY )); then
    echo "✓ Dry run: installers in $OUT, nothing published"
    exit 0
fi

echo "▸ GitHub Release"
gh release upload "$TAG" "$OUT"/* --clobber
notes=$(mktemp)
# The section from "## vX.Y.Z" down to the next "## v".
awk -v h="## $TAG " 'index($0, h) == 1 { on = 1; next } on && /^## v/ { exit } on' CHANGELOG.md > "$notes"
if [[ -s $notes ]]; then
    gh release edit "$TAG" --notes-file "$notes"
else
    echo "! CHANGELOG.md has no '## $TAG' section; the generated notes stay" >&2
fi
rm -f "$notes"

# The tap checks every 3 hours anyway. CI's GH_TOKEN can't reach another repo: use the
# account gh is logged in with.
env -u GH_TOKEN gh workflow run bump.yml --repo oh-my-oops/homebrew-tap ||
    echo "! Could not start the tap's bump; it runs by itself within 3 hours" >&2
echo "✓ Desktop installers for $TAG published"
