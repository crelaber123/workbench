#!/usr/bin/env bash
#
# Build Workbench source release tarball.
#
# Usage:
#   ./scripts/release/build-source-release.sh [VERSION]
#
# Output:
#   dist/workbench-source.tar.gz
#
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PKG="${ROOT}/scripts/release/package"
EXCLUDES="${ROOT}/scripts/release/source-excludes.txt"
cd "$ROOT"

VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}"
PKG_NAME="workbench-source"

DIST="${ROOT}/dist"
STAGING="${DIST}/${PKG_NAME}"
ARCHIVE="${DIST}/${PKG_NAME}.tar.gz"

log() { printf '[build-source] %s\n' "$*"; }
die() { printf '[build-source] ERROR: %s\n' "$*" >&2; exit 1; }

command -v rsync >/dev/null || die "rsync is required"
[[ -f "$EXCLUDES" ]] || die "Missing exclude file: $EXCLUDES"
[[ -f "${ROOT}/server/go.mod" ]] || die "server/go.mod not found"
[[ -f "${ROOT}/server/main.go" ]] || die "server/main.go not found"

log "Cleaning previous source staging..."
rm -rf "$STAGING"
mkdir -p "$STAGING" "$DIST"

log "Staging source tree..."
rsync -a --exclude-from="$EXCLUDES" "${ROOT}/" "${STAGING}/"

log "Adding release install assets..."
mkdir -p "${STAGING}/sql" "${STAGING}/systemd" "${STAGING}/nginx" "${STAGING}/launchd"
cp "${PKG}/install.sh" "${STAGING}/install.sh"
cp "${PKG}/uninstall.sh" "${STAGING}/uninstall.sh"
cp "${PKG}/README.md" "${STAGING}/README.md"
cp "${PKG}/config.prod.yaml" "${STAGING}/config.prod.yaml"
cp "${PKG}/systemd/workbench.service" "${STAGING}/systemd/"
cp "${PKG}/nginx/workbench.conf" "${STAGING}/nginx/"
cp "${PKG}/launchd/com.workbench.server.plist" "${STAGING}/launchd/"
cp -a "${ROOT}/server/migrations/." "${STAGING}/sql/"
chmod +x "${STAGING}/install.sh" "${STAGING}/uninstall.sh"

cat > "${STAGING}/VERSION" <<EOF
version=${VERSION}
package=source
built_at=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
EOF

for leaked in .cursor .codegraph .idea dist; do
  [[ -e "${STAGING}/${leaked}" ]] && die "Exclude failed: ${leaked} still in package"
done

FILE_COUNT="$(find "$STAGING" -type f | wc -l | tr -d ' ')"
log "Staged ${FILE_COUNT} files"

log "Creating ${ARCHIVE}"
tar -czf "$ARCHIVE" -C "$DIST" "$PKG_NAME"

if command -v shasum >/dev/null 2>&1; then
  shasum -a 256 "$ARCHIVE" > "${ARCHIVE}.sha256"
elif command -v sha256sum >/dev/null 2>&1; then
  sha256sum "$ARCHIVE" > "${ARCHIVE}.sha256"
fi

log "Package ready: ${ARCHIVE}"
log "Install: tar xzf ${ARCHIVE} && cd ${PKG_NAME} && ./install.sh --from-source"
