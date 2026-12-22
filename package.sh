#!/bin/sh
# Builds the release files into a folder: ./package.sh OUT
set -eu
cd "$(dirname "$0")"
mkdir -p "$1"
out=$(cd "$1" && pwd)

build() {
  os=$1 arch=$2 name=idle-terminal-$1-$2 bin=idle-terminal
  [ "$os" = windows ] && bin=idle-terminal.exe
  d=$(mktemp -d)
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "$d/$bin" .
  cp LICENSE THIRD-PARTY-LICENSES.txt "$d"
  if [ "$os" = windows ]; then (cd "$d" && zip -q "$out/$name.zip" ./*)
  else tar -C "$d" -czf "$out/$name.tar.gz" "$bin" LICENSE THIRD-PARTY-LICENSES.txt; fi
  rm -rf "$d"
}

pids=
for os in darwin linux windows; do
  for arch in amd64 arm64; do
    build $os $arch &
    pids="$pids $!"
  done
done
for p in $pids; do wait "$p"; done

cd "$out"
if command -v sha256sum >/dev/null; then sha256sum idle-terminal-*; else shasum -a 256 idle-terminal-*; fi > checksums.txt
cat checksums.txt
