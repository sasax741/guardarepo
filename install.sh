#!/bin/sh
set -eu

REPO="sasax741/guardarepo"
BIN="guarda"
VERSION="${GUARDA_VERSION:-}"
INSTALL_DIR="${GUARDA_INSTALL_DIR:-$HOME/.local/bin}"

usage() {
	cat <<'EOF'
Install the latest guarda release on Linux or macOS.

Usage:
  install.sh [--version vX.Y.Z] [--install-dir DIR]

Options:
  --version VER       Release tag to install (default: latest)
  --install-dir DIR   Destination directory (default: ~/.local/bin)

Environment:
  GUARDA_VERSION      Same as --version
  GUARDA_INSTALL_DIR  Same as --install-dir
EOF
}

fail() {
	printf 'guarda: %s\n' "$*" >&2
	exit 1
}

while [ "$#" -gt 0 ]; do
	case "$1" in
	--version)
		[ "$#" -ge 2 ] || fail "--version needs a value"
		VERSION="$2"
		shift 2
		;;
	--install-dir)
		[ "$#" -ge 2 ] || fail "--install-dir needs a value"
		INSTALL_DIR="$2"
		shift 2
		;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		fail "unknown option: $1 (try --help)"
		;;
	esac
done

case "$INSTALL_DIR" in
"~/"*) INSTALL_DIR="$HOME/${INSTALL_DIR#~/}" ;;
esac

command -v uname >/dev/null 2>&1 || fail "uname is required"
command -v tar >/dev/null 2>&1 || fail "tar is required"
if ! command -v curl >/dev/null 2>&1 && ! command -v wget >/dev/null 2>&1; then
	fail "curl or wget is required"
fi
if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
	fail "sha256sum or shasum is required"
fi

download() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$1" -o "$2"
	else
		wget -qO "$2" "$1"
	fi
}

if [ -z "$VERSION" ] || [ "$VERSION" = "latest" ]; then
	if command -v curl >/dev/null 2>&1; then
		latest_url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest")
		case "$latest_url" in
		*/releases/tag/*) VERSION="${latest_url##*/}" ;;
		*) fail "could not resolve the latest release" ;;
		esac
	else
		latest_json=$(wget -qO- "https://api.github.com/repos/$REPO/releases/latest")
		VERSION=$(printf '%s\n' "$latest_json" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | sed -n '1p')
		[ -n "$VERSION" ] || fail "could not resolve the latest release"
	fi
fi

case "$VERSION" in
v*) ;;
*) VERSION="v$VERSION" ;;
esac

os=$(uname -s)
case "$os" in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) fail "unsupported OS: $os (use install.ps1 on Windows)" ;;
esac

arch=$(uname -m)
case "$arch" in
x86_64 | amd64) arch=amd64 ;;
arm64 | aarch64) arch=arm64 ;;
*) fail "unsupported architecture: $arch" ;;
esac

version="${VERSION#v}"
asset="${BIN}_${version}_${os}_${arch}.tar.gz"
base="https://github.com/$REPO/releases/download/$VERSION"
tmp=$(mktemp -d "${TMPDIR:-/tmp}/guarda.XXXXXX") || fail "could not create temp directory"
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

printf 'Downloading %s ...\n' "$asset"
download "$base/$asset" "$tmp/$asset" || fail "could not download $asset"
download "$base/checksums.txt" "$tmp/checksums.txt" || fail "could not download checksums.txt"

expected=$(awk -v asset="$asset" '$2 == asset { print $1 }' "$tmp/checksums.txt")
[ -n "$expected" ] || fail "checksum not found for $asset"
if command -v sha256sum >/dev/null 2>&1; then
	actual=$(sha256sum "$tmp/$asset" | awk '{ print $1 }')
else
	actual=$(shasum -a 256 "$tmp/$asset" | awk '{ print $1 }')
fi
[ "$actual" = "$expected" ] || fail "checksum mismatch for $asset"

tar -xzf "$tmp/$asset" -C "$tmp" "$BIN" || fail "could not extract $asset"
mkdir -p "$INSTALL_DIR" || fail "could not create $INSTALL_DIR"
if ! install -m 755 "$tmp/$BIN" "$INSTALL_DIR/$BIN" 2>/dev/null; then
	cp "$tmp/$BIN" "$INSTALL_DIR/$BIN" || fail "could not write to $INSTALL_DIR"
	chmod 755 "$INSTALL_DIR/$BIN"
fi

printf 'guarda %s installed at %s/%s\n' "${VERSION#v}" "$INSTALL_DIR" "$BIN"
case ":$PATH:" in
*":$INSTALL_DIR:"*) ;;
*) printf 'Add it to PATH:\n  export PATH="%s:$PATH"\n' "$INSTALL_DIR" ;;
esac
