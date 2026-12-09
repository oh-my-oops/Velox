#!/usr/bin/env bash
set -euo pipefail

# ── Velox Release Script ─────────────────────────────────────────────
# Usage:
#   ./scripts/release.sh              # auto-bump patch (v0.1.0 → v0.1.1)
#   ./scripts/release.sh patch        # same as above
#   ./scripts/release.sh minor        # v0.1.1 → v0.2.0
#   ./scripts/release.sh major        # v0.2.0 → v1.0.0
#   ./scripts/release.sh v0.3.0       # explicit version
#
#   ./scripts/release.sh [patch|minor|major|vX.Y.Z] --tag-only
#       Only bump the version files (if needed), commit, tag, push main + tag.
#       The self-hosted runner (.github/workflows/release.yml) sees the tag and
#       builds + publishes. CHANGELOG and the app_versions migration seed stay
#       manual: commit them before running this.
#   ./scripts/release.sh --from-tag vX.Y.Z [--dry-run]
#       Used by CI: build + publish an existing tag. HEAD must be at the tag and
#       the version files must already say X.Y.Z. --dry-run builds the images
#       and the APK but publishes nothing.
#
# Files outside git that the build needs (override with env vars):
#   VELOX_KEYSTORE  release keystore, default ~/.config/velox/velox-release.keystore
#   VELOX_KEYSTORE_PASSWORD  its password, else read from ~/.config/velox/keystore.env
#   ANDROID_HOME    Android SDK, default ~/Android/Sdk (android/local.properties wins)
#   Docker Desktop running and logged in to Docker Hub + ghcr.io
# ─────────────────────────────────────────────────────────────────────

DOCKER_REPO="doublefeel/velox"
GHCR_REPO="ghcr.io/oh-my-oops/velox"
PLATFORMS="linux/amd64,linux/arm64"

# ── Colors ───────────────────────────────────────────────────────────
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

info()  { echo -e "${CYAN}▸${NC} $1"; }
ok()    { echo -e "${GREEN}✓${NC} $1"; }
warn()  { echo -e "${YELLOW}!${NC} $1"; }
fail()  { echo -e "${RED}✗${NC} $1"; exit 1; }

# ── Arguments ────────────────────────────────────────────────────────
BUMP=patch TAG_ONLY=0 FROM_TAG=0 DRY=0
for a in "$@"; do
    case "$a" in
        --tag-only) TAG_ONLY=1 ;;
        --from-tag) FROM_TAG=1 ;;
        --dry-run)  DRY=1 ;;
        *)          BUMP="$a" ;;
    esac
done
if (( TAG_ONLY && FROM_TAG )); then fail "--tag-only and --from-tag cannot be combined"; fi
if (( DRY && ! FROM_TAG )); then fail "--dry-run only works with --from-tag"; fi
if (( FROM_TAG )) && [[ ! "$BUMP" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    fail "--from-tag needs a tag like v1.2.3"
fi

# Local runs keep going on these errors (as before); CI must fail instead.
soft_fail() { if (( FROM_TAG )); then fail "$1"; else warn "$1"; fi; }

# ── Pre-flight checks ───────────────────────────────────────────────
if (( ! TAG_ONLY )); then
    command -v docker >/dev/null || fail "docker not found"
fi
command -v git >/dev/null    || fail "git not found"
if (( ! TAG_ONLY )); then
    command -v gh >/dev/null     || fail "gh (GitHub CLI) not found"
fi
if (( TAG_ONLY || FROM_TAG )); then
    command -v python3 >/dev/null || fail "python3 not found"
fi

# Must be in repo root
cd "$(git rev-parse --show-toplevel)" || fail "not a git repository"

# Files outside git that the APK build needs (a CI checkout does not have them).
# android/app/build.gradle.kts reads VELOX_KEYSTORE and VELOX_KEYSTORE_PASSWORD.
export VELOX_KEYSTORE="${VELOX_KEYSTORE:-$HOME/.config/velox/velox-release.keystore}"
if [[ -z "${VELOX_KEYSTORE_PASSWORD:-}" && -f "$HOME/.config/velox/keystore.env" ]]; then
    # shellcheck disable=SC1091
    source "$HOME/.config/velox/keystore.env"
fi
export VELOX_KEYSTORE_PASSWORD="${VELOX_KEYSTORE_PASSWORD:-}"
export ANDROID_HOME="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-$HOME/Android/Sdk}}"

# Files that carry the app version (what the manual "bump to vX.Y.Z" commits change).
VERSION_FILES=(
    android/app/build.gradle.kts
    backend/cmd/server/main.go
    desktop/package.json
    desktop/src-tauri/tauri.conf.json
    desktop/src-tauri/Cargo.toml
    desktop/src-tauri/Cargo.lock
)

# version_files get        → prints "<version> <file>" for each file (Android first)
# version_files set X.Y.Z  → writes X.Y.Z into each file, Android versionCode = X*10000+Y*100+Z
version_files() {
    python3 - "$@" <<'PY'
import re, sys
mode = sys.argv[1]
new = sys.argv[2] if mode == "set" else None
pats = {
    "android/app/build.gradle.kts": r'(versionName = ")([^"]+)(")',
    "backend/cmd/server/main.go": r'(const version = "velox v)([^"]+)(")',
    "desktop/package.json": r'(\n  "version": ")([^"]+)(")',
    "desktop/src-tauri/tauri.conf.json": r'(\n  "version": ")([^"]+)(")',
    "desktop/src-tauri/Cargo.toml": r'(\[package\]\nname = "velox-desktop"\nversion = ")([^"]+)(")',
    "desktop/src-tauri/Cargo.lock": r'(name = "velox-desktop"\nversion = ")([^"]+)(")',
}
for path, pat in pats.items():
    text = open(path).read()
    found = re.findall(pat, text)
    if len(found) != 1:
        sys.exit(f"{path}: expected one version, found {len(found)}")
    if mode == "get":
        print(found[0][1], path)
        continue
    text = re.sub(pat, lambda m: m.group(1) + new + m.group(3), text)
    if path.endswith("build.gradle.kts"):
        major, minor, patch = (int(x) for x in new.split("."))
        text, n = re.subn(r"versionCode = \d+", f"versionCode = {major * 10000 + minor * 100 + patch}", text)
        if n != 1:
            sys.exit(f"{path}: expected one versionCode, found {n}")
    open(path, "w").write(text)
PY
}

if (( TAG_ONLY || FROM_TAG )); then
    FILE_VERSIONS=$(version_files get) || fail "Cannot read the version files"
    APP_VER="${FILE_VERSIONS%% *}"   # Android versionName
fi

if (( FROM_TAG )); then
    # CI checks out the tag itself (detached HEAD is fine): build exactly that commit.
    TAG_COMMIT=$(git rev-parse -q --verify "${BUMP}^{commit}" || true)
    [[ -n "$TAG_COMMIT" && "$(git rev-parse HEAD)" == "$TAG_COMMIT" ]] || fail "HEAD is not at tag $BUMP"
    while read -r v f; do
        [[ "$v" == "${BUMP#v}" ]] || fail "$f says version $v but the tag is $BUMP (make tags with --tag-only)"
    done <<< "$FILE_VERSIONS"
    [[ -f "$VELOX_KEYSTORE" ]] || fail "Release keystore not found: $VELOX_KEYSTORE (set VELOX_KEYSTORE)"
    [[ -n "$VELOX_KEYSTORE_PASSWORD" ]] \
        || fail "Keystore password missing: set VELOX_KEYSTORE_PASSWORD or write it to ~/.config/velox/keystore.env"
    [[ -d "$ANDROID_HOME" || -f android/local.properties ]] || fail "Android SDK not found: $ANDROID_HOME (set ANDROID_HOME)"
fi

# Check for uncommitted changes (CI builds the tag, not the working tree)
if (( ! FROM_TAG )) && [[ -n "$(git status --porcelain)" ]]; then
    warn "You have uncommitted changes:"
    git status --short
    echo ""
    read -p "Continue anyway? (y/N) " -r
    [[ $REPLY =~ ^[Yy]$ ]] || exit 1
fi

# ── Determine version ───────────────────────────────────────────────
LATEST_TAG=$(git tag -l 'v*' --sort=-v:refname | head -1)
if [[ -z "$LATEST_TAG" ]]; then
    LATEST_TAG="v0.0.0"
    info "No existing tags found, starting from v0.0.0"
else
    info "Latest tag: $LATEST_TAG"
fi

# Parse current version
IFS='.' read -r MAJOR MINOR PATCH <<< "${LATEST_TAG#v}"

case "$BUMP" in
    patch)
        PATCH=$((PATCH + 1))
        NEW_VERSION="v${MAJOR}.${MINOR}.${PATCH}"
        ;;
    minor)
        MINOR=$((MINOR + 1))
        PATCH=0
        NEW_VERSION="v${MAJOR}.${MINOR}.${PATCH}"
        ;;
    major)
        MAJOR=$((MAJOR + 1))
        MINOR=0
        PATCH=0
        NEW_VERSION="v${MAJOR}.${MINOR}.${PATCH}"
        ;;
    v*)
        NEW_VERSION="$BUMP"
        ;;
    *)
        fail "Invalid bump type: $BUMP (use patch|minor|major|vX.Y.Z)"
        ;;
esac

if (( TAG_ONLY )); then
    [[ "$(git rev-parse --abbrev-ref HEAD)" == main ]] || fail "--tag-only must run on branch main"
    LOWEST=$(printf '%s\n%s\n' "$APP_VER" "${NEW_VERSION#v}" | sort -V | head -1)
    [[ "$LOWEST" == "$APP_VER" ]] \
        || fail "Version files already say $APP_VER, newer than $NEW_VERSION (use: scripts/release.sh v$APP_VER --tag-only)"
    if git rev-parse -q --verify "refs/tags/$NEW_VERSION" >/dev/null; then fail "Tag $NEW_VERSION already exists"; fi
    [[ -z "$(git ls-remote --tags origin "refs/tags/$NEW_VERSION")" ]] || fail "Tag $NEW_VERSION already exists on origin"
    git diff --quiet HEAD -- "${VERSION_FILES[@]}" || fail "Version files have uncommitted changes: ${VERSION_FILES[*]}"
    grep -q "^## ${NEW_VERSION} " CHANGELOG.md \
        || warn "CHANGELOG.md has no '## ${NEW_VERSION}' section (the app_versions migration seed is manual too)"
fi

echo ""
echo -e "  ${CYAN}Release Plan${NC}"
echo -e "  ─────────────────────────────"
echo -e "  Version:    ${GREEN}${NEW_VERSION}${NC}"
echo -e "  Docker:     ${DOCKER_REPO}:${NEW_VERSION#v}"
echo -e "              ${DOCKER_REPO}:latest"
echo -e "              ${GHCR_REPO}:${NEW_VERSION#v} + :latest"
echo -e "  Platforms:  ${PLATFORMS}"
if (( TAG_ONLY )); then
    echo -e "  Here:       bump + commit + tag + push only; CI builds and publishes"
fi
if (( FROM_TAG )); then
    echo -e "  Mode:       existing tag$( ((DRY)) && echo ', dry run: build only, publish nothing' || true)"
fi
echo -e "  ─────────────────────────────"
echo ""
if (( ! FROM_TAG )); then
    read -p "Proceed? (y/N) " -r
    [[ $REPLY =~ ^[Yy]$ ]] || exit 0
fi

# ── Step 1: Create git tag ───────────────────────────────────────────
if (( ! FROM_TAG )); then
    if (( TAG_ONLY )) && [[ "${NEW_VERSION#v}" != "$APP_VER" ]]; then
        info "Bumping version files ${APP_VER} → ${NEW_VERSION#v}..."
        version_files set "${NEW_VERSION#v}"
        git commit -q -m "Make(release): bump to ${NEW_VERSION}" -- "${VERSION_FILES[@]}"
        ok "Committed version bump"
    fi
    info "Creating git tag ${NEW_VERSION}..."
    git tag -a "$NEW_VERSION" -m "Release ${NEW_VERSION}"
    ok "Tag ${NEW_VERSION} created"
fi

if (( TAG_ONLY )); then
    info "Pushing main + tag ${NEW_VERSION}..."
    git push origin main \
        || fail "Pushing main failed; tag ${NEW_VERSION} is only local (undo: git tag -d ${NEW_VERSION})"
    git push origin "$NEW_VERSION" || fail "Pushing tag failed (retry: git push origin ${NEW_VERSION})"
    echo ""
    ok "Pushed tag ${NEW_VERSION}; CI builds and publishes it:"
    echo "  https://github.com/oh-my-oops/Velox/actions/workflows/release.yml"
    exit 0
fi

# ── Step 2: Build & push per-platform, then merge manifest ───────────
VERSION_NUM="${NEW_VERSION#v}"
PUSH=(--push)
if (( DRY )); then PUSH=(); fi

info "Building per-platform images..."
echo ""

# Build each platform separately (more reliable, can retry individually)
for PLAT in ${PLATFORMS//,/ }; do
    PLAT_TAG="${PLAT//\//-}"  # linux/amd64 → linux-amd64
    info "Building ${PLAT}..."
    docker buildx build \
        --platform "$PLAT" \
        --tag "${DOCKER_REPO}:${VERSION_NUM}-${PLAT_TAG}" \
        --build-arg VERSION="${VERSION_NUM}" \
        "${PUSH[@]}" \
        . || fail "Failed to build ${PLAT}"
    ok "$( ((DRY)) && echo Built || echo Pushed ) ${DOCKER_REPO}:${VERSION_NUM}-${PLAT_TAG}"
    echo ""
done

if (( ! DRY )); then
    # Merge into multi-arch manifest
    info "Creating multi-arch manifest..."
    PLAT_TAGS=()
    for PLAT in ${PLATFORMS//,/ }; do
        PLAT_TAG="${PLAT//\//-}"
        PLAT_TAGS+=("${DOCKER_REPO}:${VERSION_NUM}-${PLAT_TAG}")
    done

    docker buildx imagetools create \
        --tag "${DOCKER_REPO}:${VERSION_NUM}" \
        --tag "${DOCKER_REPO}:latest" \
        --tag "${GHCR_REPO}:${VERSION_NUM}" \
        --tag "${GHCR_REPO}:latest" \
        "${PLAT_TAGS[@]}"

    echo ""
    ok "Pushed ${DOCKER_REPO}:${VERSION_NUM} (multi-arch)"
    ok "Pushed ${DOCKER_REPO}:latest (multi-arch)"
    ok "Pushed ${GHCR_REPO}:${VERSION_NUM} + :latest (multi-arch)"
fi

# ── Step 3: Push git tag (CI: the tag is already on origin) ──────────
if (( ! FROM_TAG )); then
    info "Pushing tag to remote..."
    git push origin "$NEW_VERSION" 2>/dev/null || warn "Failed to push tag (no remote or auth issue)"
fi

# ── Step 4: Build Android APK ────────────────────────────────────────
info "Building Android APK..."
APK_DEST="velox-${NEW_VERSION}.apk"
GRADLE_ARGS=(assembleRelease)
# CI: no daemon left behind after the job (RAM on this PC is tight).
if (( FROM_TAG )); then GRADLE_ARGS+=(--no-daemon); fi
if [[ -d "android" ]]; then
    pushd android > /dev/null
    chmod +x gradlew
    ./gradlew "${GRADLE_ARGS[@]}" || soft_fail "Failed to build Android APK"
    popd > /dev/null

    # Find APK (could be app-release.apk or app-release-unsigned.apk)
    APK_SRC=$(find android/app/build/outputs/apk/release -name "*.apk" | head -1)
    if [[ -n "$APK_SRC" && -f "$APK_SRC" ]]; then
        cp "$APK_SRC" "$APK_DEST"
        ok "Built APK: $APK_DEST"
    else
        soft_fail "APK file not found at $APK_SRC"
    fi
else
    soft_fail "android directory not found, skipping APK build"
fi

if (( DRY )); then
    echo ""
    ok "Dry run done: images and APK built, nothing published"
    exit 0
fi

# ── Step 5: Upload to GitHub Release ─────────────────────────────────
info "Creating GitHub Release..."
if [[ -f "$APK_DEST" ]]; then
    # Create release and upload APK artifact
    gh release create "$NEW_VERSION" "$APK_DEST" --title "Release $NEW_VERSION" --generate-notes || soft_fail "Failed to create GitHub Release"
    ok "GitHub Release $NEW_VERSION created with APK"
else
    # Create release without artifact
    gh release create "$NEW_VERSION" --title "Release $NEW_VERSION" --generate-notes || soft_fail "Failed to create GitHub Release"
    ok "GitHub Release $NEW_VERSION created"
fi

# ── Done ─────────────────────────────────────────────────────────────
echo ""
echo -e "  ${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "  ${GREEN}  Release ${NEW_VERSION} complete!${NC}"
echo -e "  ${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo ""
echo -e "  Docker Hub: https://hub.docker.com/r/${DOCKER_REPO}"
echo ""
echo -e "  Users can pull with:"
echo -e "    ${CYAN}docker pull ${DOCKER_REPO}:${VERSION_NUM}${NC}"
echo -e "    ${CYAN}docker pull ${DOCKER_REPO}:latest${NC}"
echo ""
