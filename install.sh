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
sudo_cmd="${XME_SUDO:-sudo}"
tty_dev="${XME_TTY:-/dev/tty}"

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

pick_downloader() {
	downloader="${XME_DOWNLOADER:-}"
	if [ -z "$downloader" ]; then
		if command -v curl >/dev/null 2>&1; then
			downloader=curl
		elif command -v wget >/dev/null 2>&1; then
			downloader=wget
		else
			die "curl or wget required"
		fi
	fi
	case "$downloader" in
	curl | wget) ;;
	*) die "unsupported downloader: $downloader" ;;
	esac
}

# fetch URL OUT
fetch() {
	if [ "$downloader" = curl ]; then
		curl -fsSL -o "$2" "$1"
	else
		wget -q -O "$2" "$1"
	fi
}

# latest_tag_url prints the URL that <base>/latest redirects to (.../tag/vX.Y.Z).
latest_tag_url() {
	if [ "$downloader" = curl ]; then
		curl -fsSLI -o /dev/null -w '%{url_effective}' "$base/latest"
	else
		wget -S --spider "$base/latest" 2>&1 | awk 'tolower($1) == "location:" { l = $2 } END { print l }'
	fi
}

resolve_version() {
	version="${XME_VERSION:-}"
	if [ -z "$version" ]; then
		tag_url="$(latest_tag_url | tr -d '\r')" || tag_url=""
		case "$tag_url" in
		*/tag/v*) version="${tag_url##*/tag/v}" ;;
		*) die "cannot resolve latest version from $base/latest" ;;
		esac
	fi
	version="${version#v}"
}

# choose_dir sets dir and use_sudo.
choose_dir() {
	use_sudo=""
	if [ -n "${XME_INSTALL_DIR:-}" ]; then
		dir="$XME_INSTALL_DIR"
	elif [ -d "$system_dir" ] && [ -w "$system_dir" ]; then
		dir="$system_dir"
	elif sudo_usable; then
		dir="$system_dir"
		use_sudo="$sudo_cmd"
		log "cannot write $dir directly, using $sudo_cmd"
	else
		dir="$HOME/.local/bin"
	fi
}

# sudo_usable: sudo exists and either needs no password or can prompt on a terminal.
sudo_usable() {
	command -v "$sudo_cmd" >/dev/null 2>&1 || return 1
	"$sudo_cmd" -n true 2>/dev/null && return 0
	(: <"$tty_dev") 2>/dev/null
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

# as_owner CMD... runs CMD, through sudo when the install dir needs it.
as_owner() {
	if [ -n "$use_sudo" ]; then
		"$use_sudo" "$@"
	else
		"$@"
	fi
}

# install_bin SRC DIR
install_bin() {
	as_owner mkdir -p "$2"
	tmp_bin="$2/.xme.tmp.$$"
	as_owner cp "$1" "$tmp_bin"
	as_owner chmod 755 "$tmp_bin"
	as_owner mv -f "$tmp_bin" "$2/xme"
}

main() {
	detect_platform
	pick_downloader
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

	choose_dir
	install_bin "$tmp/xme" "$dir" || die "cannot install into $dir; set XME_INSTALL_DIR=\$HOME/.local/bin to install without sudo"
	log "installed $dir/xme"
	case ":$PATH:" in
	*":$dir:"*) ;;
	*) log "$dir is not on PATH; add it, e.g. export PATH=\"$dir:\$PATH\"" ;;
	esac
	"$dir/xme" version
}

main "$@"
