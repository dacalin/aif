#!/bin/sh
set -eu
version=${VERSION:-dev}
case "$version" in
    v[0-9]*) test -f "migrations/$version/MIGRATION.md" || { echo "Missing migrations/$version/MIGRATION.md" >&2; exit 1; } ;;
esac
case "$version" in *[!A-Za-z0-9._+-]*) echo "Invalid VERSION" >&2; exit 1 ;; esac
mkdir -p dist
for system in linux darwin windows; do
    for arch in amd64 arm64; do
        file=aif-$system-$arch
        if [ "$system" = windows ]; then file=$file.exe; fi
        echo "Building $file ($version)"
        CGO_ENABLED=0 GOOS=$system GOARCH=$arch go build -buildvcs=false -trimpath \
            -ldflags "-s -w -X main.buildVersion=$version" -o "dist/$file" ./cmd/aif
    done
done
cp install.sh install.ps1 dist/
cd dist
set -- aif-linux-amd64 aif-linux-arm64 aif-darwin-amd64 aif-darwin-arm64 \
    aif-windows-amd64.exe aif-windows-arm64.exe install.sh install.ps1
if command -v sha256sum >/dev/null; then
    sha256sum "$@" > SHA256SUMS
else
    shasum -a 256 "$@" > SHA256SUMS
fi
