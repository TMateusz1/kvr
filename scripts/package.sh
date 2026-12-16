#!/usr/bin/env bash
# Build the release archives and the Linux executables used by Docker.
set -euo pipefail
cd "$(dirname "$0")/.."
tag=${1:?expected a version tag, e.g. v1.2.3}
number='(0|[1-9][0-9]*)'
if [[ ! $tag =~ ^v$number\.$number\.$number$ || ${#tag} -gt 128 ]]; then
  echo "Expected vMAJOR.MINOR.PATCH, got $tag" >&2
  exit 1
fi

mise run web
mkdir -p dist/bin
archives=()
for os in linux darwin windows; do
  for arch in amd64 arm64; do
    if [[ "$os" == windows ]]; then
      binary="dist/bin/kvr-$os-$arch.exe"
      archive="kvr_${tag}_${os}_${arch}.zip"
    else
      binary="dist/bin/kvr-$os-$arch"
      archive="kvr_${tag}_${os}_${arch}.tar.gz"
    fi
    echo "Packaging $archive"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$binary" ./cmd/kvr
    if [[ "$os" == windows ]]; then
      cp "$binary" dist/kvr.exe
      rm -f "dist/$archive"
      (cd dist && zip -q "$archive" kvr.exe)
    else
      cp "$binary" dist/kvr
      tar -czf "dist/$archive" -C dist kvr
    fi
    archives+=("$archive")
  done
done
rm -f dist/kvr dist/kvr.exe
cd dist
if command -v sha256sum >/dev/null; then
  sha256sum "${archives[@]}" > SHA256SUMS
else
  shasum -a 256 "${archives[@]}" > SHA256SUMS
fi
