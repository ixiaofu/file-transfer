#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
export COPYFILE_DISABLE=1 MACOSX_DEPLOYMENT_TARGET=13.0 CGO_ENABLED=1
export DEVELOPER_DIR="${DEVELOPER_DIR:-/Applications/Xcode.app/Contents/Developer}"
export CGO_CFLAGS="-O2 -mmacosx-version-min=13.0" CGO_LDFLAGS="-mmacosx-version-min=13.0"
out="${1:-$PWD}"
mkdir -p "$out"
work="$(mktemp -d)"
bundle="$work/FileTransfer.app"
resources="$bundle/Contents/Resources"
exe="$bundle/Contents/MacOS/FileTransfer"
brand=design/concepts/slices/brand
mkdir -p "$resources" "$(dirname "$exe")"
plutil -lint Info.plist
cp Info.plist "$bundle/Contents/"
cp "$brand/filetransfer.icns" "$resources/FileTransfer.icns"
cp "$brand/MenuBarTemplate.png" "$brand/MenuBarTemplate@2x.png" "$resources/"
cp "$brand/mark.png" "$brand/mark@2x.png" "$resources/"
cp THIRD_PARTY.txt "$resources/"
for arch in arm64 amd64; do
    GOOS=darwin GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$work/$arch" .
done
xcrun lipo -create "$work/arm64" "$work/amd64" -output "$exe"
chmod 755 "$exe"
codesign --force --sign - --timestamp=none "$bundle"
codesign --verify --strict --verbose=2 "$bundle"
ditto -c -k --norsrc --keepParent "$bundle" "$out/FileTransfer-macOS.zip"
ditto --norsrc --noextattr "$bundle" "$out/FileTransfer.app"
codesign --verify --strict --verbose=2 "$out/FileTransfer.app"
file "$out/FileTransfer.app/Contents/MacOS/FileTransfer"
