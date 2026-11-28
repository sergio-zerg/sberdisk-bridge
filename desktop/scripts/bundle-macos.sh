#!/bin/sh
# Builds an unsigned "SberDisk Bridge.app" into desktop/dist/ (ad-hoc code
# signature only: a downloaded copy is stopped by macOS on the first start,
# see docs/desktop.md) and the release archive dist/SberDisk-Bridge-macos.zip
# with its SHA-256.
# Usage: scripts/bundle-macos.sh [version]      — run from desktop/
set -eu

cd "$(dirname "$0")/.."
version="${1:-0.5.1}"
app="dist/SberDisk Bridge.app"

rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"

# Universal binary: Apple Silicon and Intel.
for arch in arm64 amd64; do
	CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" MACOSX_DEPLOYMENT_TARGET=12.0 \
		go build -trimpath -ldflags "-s -w" -o "dist/sberdisk-tray-$arch" .
done
lipo -create -output "$app/Contents/MacOS/sberdisk-tray" dist/sberdisk-tray-arm64 dist/sberdisk-tray-amd64
rm dist/sberdisk-tray-arm64 dist/sberdisk-tray-amd64

sed "s/__VERSION__/$version/g" build/macos/Info.plist > "$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist" >/dev/null

# Icon: icons/app-light.png → AppIcon.icns.
set_dir="$(mktemp -d)/AppIcon.iconset"
mkdir -p "$set_dir"
for s in 16 32 128 256 512; do
	sips -z "$s" "$s" icons/app-light.png --out "$set_dir/icon_${s}x${s}.png" >/dev/null
	d=$((s * 2))
	sips -z "$d" "$d" icons/app-light.png --out "$set_dir/icon_${s}x${s}@2x.png" >/dev/null
done
iconutil -c icns -o "$app/Contents/Resources/AppIcon.icns" "$set_dir"
rm -rf "$(dirname "$set_dir")"

codesign --force --deep --sign - "$app"
codesign --verify "$app"
echo "built: $app ($(du -sh "$app" | cut -f1))"

# Release archive: ditto keeps the bundle's attributes and signature.
zip="dist/SberDisk-Bridge-macos.zip"
rm -f "$zip" "$zip.sha256"
ditto -c -k --keepParent "$app" "$zip"
(cd dist && shasum -a 256 "$(basename "$zip")" > "$(basename "$zip").sha256")
echo "built: $zip ($(du -h "$zip" | cut -f1)), $(cut -d' ' -f1 "$zip.sha256")"
