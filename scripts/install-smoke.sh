#!/usr/bin/env bash
# Builds real snapshot release archives with GoReleaser and installs one with install.sh,
# proving the script's archive and checksum names match GoReleaser output.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

goreleaser release --snapshot --clean --skip=publish >/dev/null
ver="$(jq -r .version dist/metadata.json)"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/srv/download/v$ver"
cp dist/*.tar.gz dist/checksums.txt "$tmp/srv/download/v$ver/"

XME_DOWNLOAD_BASE="file://$tmp/srv" XME_VERSION="$ver" XME_INSTALL_DIR="$tmp/bin" XME_DOWNLOADER=curl \
	sh install.sh

out="$("$tmp/bin/xme" version)"
if [[ "$out" != *"$ver"* ]]; then
	echo "install-smoke: installed xme reports '$out', want version $ver" >&2
	exit 1
fi
echo "install-smoke: ok ($ver)"
