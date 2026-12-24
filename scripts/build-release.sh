#!/usr/bin/env bash
# Builds release archives into dist/. Usage: scripts/build-release.sh v0.1.0
set -euo pipefail

version=${1:?usage: build-release.sh VERSION}
rm -rf build dist
mkdir -p build dist

# GOOS/GOARCH  friendly-name
targets="
windows/amd64 windows-x64
darwin/arm64  mac-apple-silicon
darwin/amd64  mac-intel
linux/amd64   linux-x64
linux/arm64   linux-arm64
"

echo "$targets" | while read -r target name; do
  [ -z "$target" ] && continue
  os=${target%/*}
  arch=${target#*/}
  dir="exile-kit-$name"
  ext=""
  [ "$os" = windows ] && ext=".exe"

  mkdir -p "build/$dir"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X github.com/shubhamkokul/exile-kit/internal/cli.Version=$version" \
    -o "build/$dir/exile$ext" ./cmd/exile
  cp README.md LICENSE docs/GUIDE.md "build/$dir/"

  if [ "$os" = windows ]; then
    (cd build && zip -qr "../dist/$dir.zip" "$dir")
  else
    tar -czf "dist/$dir.tar.gz" -C build "$dir"
  fi
  echo "built dist/$dir"
done

(cd dist && sha256sum -- * > checksums.txt)
