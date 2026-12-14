#!/bin/sh
# Install or update the xme CLI from GitHub Releases (macOS and Linux).
#
#   curl -fsSL https://github.com/xm-online/xme-cli/releases/latest/download/install.sh | sh
#
# Environment:
#   XME_VERSION        version to install, e.g. 1.2.3 or v1.2.3 (default: latest release)
#   XME_INSTALL_DIR    install directory (default: /usr/local/bin, else ~/.local/bin)
#   XME_DOWNLOAD_BASE  releases base URL (default: https://github.com/xm-online/xme-cli/releases)
set -eu

base="${XME_DOWNLOAD_BASE:-https://github.com/xm-online/xme-cli/releases}"
system_dir="${XME_SYSTEM_DIR:-/usr/local/bin}"

log() { printf 'xme-install: %s\n' "$*" >&2; }
die() {
	log "error: $*"
	exit 1
}

detect_platform() {
	case "$(uname -s)" in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	*) die "unsupported OS: $(uname -s) (macOS and Linux only)" ;;
	esac
	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) die "unsupported architecture: $(uname -m) (amd64 and arm64 only)" ;;
	esac
}

resolve_version() {
	version="${XME_VERSION:-}"
	[ -n "$version" ] || die "XME_VERSION is required"
	version="${version#v}"
}

# fetch URL OUT
fetch() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL -o "$2" "$1"
	elif command -v wget >/dev/null 2>&1; then
		wget -q -O "$2" "$1"
	else
		die "curl or wget required"
	fi
}

sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		die "sha256sum or shasum required"
	fi
}

# verify FILE NAME CHECKSUMS
verify() {
	want="$(awk -v n="$2" '$2 == n { print $1 }' "$3")"
	[ -n "$want" ] || die "checksum for $2 not found in checksums.txt"
	got="$(sha256_of "$1")"
	[ "$want" = "$got" ] || die "checksum mismatch for $2 (want $want, got $got)"
}

# install_bin SRC DIR
install_bin() {
	mkdir -p "$2"
	tmp_bin="$2/.xme.tmp.$$"
	cp "$1" "$tmp_bin"
	chmod 755 "$tmp_bin"
	mv -f "$tmp_bin" "$2/xme"
}

main() {
	detect_platform
	resolve_version
	archive="xme_${version}_${os}_${arch}.tar.gz"
	url="$base/download/v$version"

	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT

	log "downloading xme $version ($os/$arch)"
	fetch "$url/$archive" "$tmp/$archive" || die "cannot download $url/$archive (does version $version exist?)"
	fetch "$url/checksums.txt" "$tmp/checksums.txt" || die "cannot download $url/checksums.txt"
	verify "$tmp/$archive" "$archive" "$tmp/checksums.txt"

	tar -xzf "$tmp/$archive" -C "$tmp" xme

	dir="${XME_INSTALL_DIR:-$system_dir}"
	install_bin "$tmp/xme" "$dir"
	log "installed $dir/xme"
	"$dir/xme" version
}

main "$@"
