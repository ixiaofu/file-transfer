#!/bin/bash
set -eu
cd "$(dirname "$0")"
mkdir -p Core/arm64-v8a
GOOS=android CGO_ENABLED=0 GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o Core/arm64-v8a/libtransfer.so .
