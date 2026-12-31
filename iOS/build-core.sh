#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
export DEVELOPER_DIR="${DEVELOPER_DIR:-/Applications/Xcode.app/Contents/Developer}"
export GOOS=ios GOARCH=arm64 CGO_ENABLED=1
for sdk in "${@:-iphoneos iphonesimulator}"; do
 for platform in $sdk; do
  target=arm64-apple-ios17.0
  if [[ "$platform" == iphonesimulator ]]; then target="$target-simulator"; fi
  export CC="$(xcrun --sdk "$platform" -f clang)"
  export CGO_CFLAGS="-isysroot $(xcrun --sdk "$platform" --show-sdk-path) -target $target -O2"
  export CGO_LDFLAGS="$CGO_CFLAGS"
  mkdir -p Core/"$platform"
  go build -trimpath -buildmode=c-archive -ldflags="-s -w" -o Core/"$platform"/libTransfer.a .
 done
done
