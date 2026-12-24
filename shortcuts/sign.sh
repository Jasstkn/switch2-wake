#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
src=shortcuts/Wake-Switch-2.plist
out=build/Wake-Switch-2.shortcut
plutil -lint "$src"
mkdir -p build
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
plutil -convert binary1 -o "$tmp/unsigned.shortcut" "$src"
shortcuts sign --mode anyone --input "$tmp/unsigned.shortcut" --output "$tmp/signed.shortcut"
mv "$tmp/signed.shortcut" "$out"
shasum -a 256 "$out"
