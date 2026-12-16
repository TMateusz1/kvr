#!/usr/bin/env bash
set -euo pipefail

tag=${1:?usage: bash tests/release.sh TAG}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT


for os in darwin linux; do
  for arch in amd64 arm64; do
    name="kvr_${tag}_${os}_${arch}.tar.gz"
    [[ -f "dist/$name" ]] || { echo "missing dist/$name" >&2; exit 1; }
    tar -tzf "dist/$name" | grep -qx kvr
    tar -xzf "dist/$name" -C "$tmp" kvr
    cmp "$tmp/kvr" "dist/bin/kvr-$os-$arch"
    rm "$tmp/kvr"
    grep -qF "$name" dist/SHA256SUMS
  done
done

for arch in amd64 arm64; do
  name="kvr_${tag}_windows_${arch}.zip"
  [[ -f "dist/$name" ]] || { echo "missing dist/$name" >&2; exit 1; }
  unzip -Z1 "dist/$name" | grep -qx kvr.exe
  unzip -q "dist/$name" kvr.exe -d "$tmp"
  cmp "$tmp/kvr.exe" "dist/bin/kvr-windows-$arch.exe"
  rm "$tmp/kvr.exe"
  grep -qF "$name" dist/SHA256SUMS
done

if command -v shasum >/dev/null; then
  (cd dist && shasum -a 256 -c SHA256SUMS)
else
  (cd dist && sha256sum -c SHA256SUMS)
fi

echo 'KVR release test passed'
