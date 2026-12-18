#!/bin/sh
# Install an AI Factory release from a local bundle or GitHub Releases.
set -eu

die() { printf 'aif installer: %s\n' "$*" >&2; exit 1; }

case "$(uname -s)" in
    Linux) system=linux ;;
    Darwin) system=darwin ;;
    MINGW*|MSYS*|CYGWIN*) system=windows ;;
    *) die "Unsupported operating system: $(uname -s)" ;;
esac
machine=$(uname -m)
if [ "$system" = windows ]; then
    machine=${PROCESSOR_ARCHITEW6432:-${PROCESSOR_ARCHITECTURE:-$machine}}
elif [ "$system" = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = 1 ]; then
    machine=arm64
fi
case "$machine" in
    x86_64|amd64|AMD64) arch=amd64 ;;
    arm64|aarch64|ARM64) arch=arm64 ;;
    *) die "Unsupported CPU: $machine. Use x86-64 or ARM64." ;;
esac

go_version=$(GOTOOLCHAIN=local go env GOVERSION 2>/dev/null) || die "Go 1.22 or later is required on PATH. See https://go.dev/dl/"
printf '%s\n' "$go_version" | awk -F. '/^go[0-9]+\.[0-9]+(\.[0-9]+)?\r?$/ {
    major=substr($1,3)+0; if (major>1 || (major==1 && $2+0>=22)) ok=1
} END {exit !ok}' || die "Found $go_version. Install Go 1.22 or later from https://go.dev/dl/"
git --version >/dev/null 2>&1 || die "Git is required on PATH. See https://git-scm.com/downloads"
if command -v sha256sum >/dev/null; then
    checksum() { sha256sum < "$1"; }
elif command -v shasum >/dev/null; then
    checksum() { shasum -a 256 < "$1"; }
else
    die "sha256sum or shasum is required"
fi

exe=aif
if [ "$system" = windows ]; then exe=aif.exe; fi
asset=aif-$system-$arch${exe#aif}
dest=${AIF_INSTALL_DIR:-"$HOME/.local/bin"}
bundle=${AIF_DIST_DIR:-}
repo=${AIF_REPO:-}
version=${AIF_VERSION:-latest}
if [ -z "$bundle" ] && [ -z "$repo" ]; then
    here=$(CDPATH='' cd -P "$(dirname "$0")" && pwd)
    if [ -f "$here/SHA256SUMS" ]; then bundle=$here
    elif [ -f "$here/dist/SHA256SUMS" ]; then bundle=$here/dist
    else die "Run make release first, or set AIF_REPO=owner/repository for a published release."
    fi
fi
if [ -z "$bundle" ]; then
    command -v curl >/dev/null || die "curl is required for downloads"
    if [ "$version" = latest ]; then release=latest/download; else release=download/$version; fi
    url=https://github.com/$repo/releases/$release
fi
fetch() {
    if [ -n "$bundle" ]; then
        cp "$bundle/$1" "$tmp/$1"
    else
        curl --proto '=https' --proto-redir '=https' -fsSL "$url/$1" -o "$tmp/$1"
    fi
}

mkdir -p "$dest"
[ ! -d "$dest/$exe" ] || die "$dest/$exe is a directory"
tmp=$(mktemp -d "$dest/.aif-install.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
fetch SHA256SUMS
fetch "$asset"
expected=$(awk -v file="$asset" '$2 == file { print $1 }' "$tmp/SHA256SUMS")
actual=$(checksum "$tmp/$asset")
[ "$expected" = "${actual%% *}" ] || die "SHA-256 verification failed for $asset"
chmod 755 "$tmp/$asset"
info=$("$tmp/$asset" --version)
case "$info" in
    "aif "*" $system/$arch"*) ;;
    *) die "Wrong binary for $system/$arch: $info" ;;
esac
if [ -z "$bundle" ] && [ "$version" != latest ]; then
    case "$info" in
        "aif $version "*) ;;
        *) die "Version mismatch: $info" ;;
    esac
fi
mv -f "$tmp/$asset" "$dest/$exe"
printf 'Installed %s in %s (%s)\n' "$info" "$dest" "$go_version"
case ":$PATH:" in
    *:"$dest":*) ;;
    *) printf 'Add this directory to PATH with\n  export PATH="%s:$PATH"\n' "$dest" ;;
esac
