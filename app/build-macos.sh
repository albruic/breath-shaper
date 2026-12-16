#!/bin/sh
# Builds the macOS release: a universal binary (Apple silicon + Intel) and a
# minimal "Breath Shaper.app" around it. Needs Xcode Command Line Tools and Go.
#   cd app && sh build-macos.sh
set -e
cd "$(dirname "$0")"
VERSION=$(sed -n 's/^const Version = "\(.*\)"/\1/p' main.go)
# Go's own minimum is macOS 13 (Go 1.25+); without this the C parts would
# require the macOS version of the SDK used to build.
export CGO_ENABLED=1 CGO_CFLAGS="-O2 -mmacosx-version-min=13.0" CGO_LDFLAGS="-mmacosx-version-min=13.0"

GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bs-arm64 .
GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bs-amd64 .
rm -f breath-shaper-macos
lipo -create -output breath-shaper-macos bs-arm64 bs-amd64
rm -f bs-arm64 bs-amd64
codesign --force -s - breath-shaper-macos   # ad-hoc signature (no Developer ID)

# Minimal app bundle. Started from it, the program moves itself to the
# background (app_darwin.go), so opening the app again shows the window.
APP="Breath Shaper.app"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS"
cp breath-shaper-macos "$APP/Contents/MacOS/breath-shaper"
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>Breath Shaper</string>
	<key>CFBundleDisplayName</key><string>Breath Shaper</string>
	<key>CFBundleIdentifier</key><string>io.github.albruic.breath-shaper</string>
	<key>CFBundleVersion</key><string>$VERSION</string>
	<key>CFBundleShortVersionString</key><string>$VERSION</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleExecutable</key><string>breath-shaper</string>
	<key>LSMinimumSystemVersion</key><string>13.0</string>
	<key>LSUIElement</key><true/>
</dict>
</plist>
PLIST
codesign --force -s - "$APP"
echo "Built breath-shaper-macos and $APP ($VERSION)"
