#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export AIF_INSTALL_DIR="$tmp/bin with spaces"
export AIF_DIST_DIR="$PWD/dist"
sh install.sh
exe="$AIF_INSTALL_DIR/aif"
"$exe" --version
mkdir "$tmp/consumer" "$tmp/fake"
(cd "$tmp/consumer" && "$exe" init --agent none >/dev/null && "$exe" validate)
sh dist/install.sh
cp "$exe" "$tmp/original"

reject() {
    if sh install.sh >"$tmp/output" 2>&1; then
        echo "Expected failure: $1" >&2
        exit 1
    fi
    grep -F "$1" "$tmp/output"
    cmp "$exe" "$tmp/original"
}

mkdir "$tmp/bad"
cp dist/SHA256SUMS "$tmp/bad/"
for binary in dist/aif-*; do
    echo corrupted >"$tmp/bad/${binary##*/}"
done
AIF_DIST_DIR="$tmp/bad" reject 'SHA-256 verification failed'
printf '#!/bin/sh\necho go1.21.13\n' >"$tmp/fake/go"
chmod +x "$tmp/fake/go"
PATH="$tmp/fake:$PATH" reject 'Install Go 1.22'
printf '#!/bin/sh\nexit 127\n' >"$tmp/fake/go"
PATH="$tmp/fake:$PATH" reject 'Go 1.22 or later is required'
printf '#!/bin/sh\necho sparc\n' >"$tmp/fake/uname"
chmod +x "$tmp/fake/uname"
PATH="$tmp/fake:$PATH" reject 'Unsupported operating system'
# Use a local transport stub to exercise both GitHub URL formats offline.
cat >"$tmp/fake/curl" <<'STUB'
#!/bin/sh
set -eu
while [ "$#" -gt 0 ]; do
    case "$1" in
        https://*) url=$1 ;;
        -o) shift; output=$1 ;;
    esac
    shift
done
case "$url" in
    "https://github.com/test/aif/releases/$EXPECTED/"*) ;;
    *) echo "Unexpected release URL: $url" >&2; exit 1 ;;
esac
cp "dist/${url##*/}" "$output"
STUB
chmod +x "$tmp/fake/curl"
mkdir "$tmp/transport"
mv "$tmp/fake/curl" "$tmp/transport/"
export PATH="$tmp/transport:$PATH" AIF_DIST_DIR='' AIF_REPO=test/aif
AIF_VERSION=latest EXPECTED=latest/download sh install.sh
AIF_VERSION="$VERSION" EXPECTED="download/$VERSION" sh install.sh
AIF_VERSION=v0.invalid EXPECTED=download/v0.invalid reject 'Version mismatch'
echo "Installer tests passed"
