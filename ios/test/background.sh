#!/bin/sh
# Does the app go on playing behind another app? Runs it in the simulator between a virtual instrument
# and a listening program (test/probe), then puts the Settings app in front for 40 seconds.
# usage: background.sh <simulator id> <path of BreathShaper.app> <folder for the pictures>
set -e
SIM=$1; APP=$2; OUT=$3; ID=io.github.albruic.breathshaper
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$OUT"
# iOS allows virtual ports only to programs that declare the audio background mode: the probe is a
# small app bundle, run directly.
mkdir -p "$OUT/Probe.app"; cp "$HERE/probe/Info.plist" "$OUT/Probe.app/"
xcrun --sdk iphonesimulator swiftc -O -target "$(uname -m)-apple-ios15.0-simulator" -o "$OUT/Probe.app/Probe" "$HERE/probe/main.swift"
xcrun simctl terminate "$SIM" $ID 2>/dev/null || true
xcrun simctl install "$SIM" "$APP"
DATA=$(xcrun simctl get_app_container "$SIM" $ID data)
mkdir -p "$DATA/Library/Application Support"
printf '{"in_port": "Test Clarinet", "out_port": "Breath Shaper (virtual output)", "lang": "%s"}' "${PAGE_LANG:-en}" > "$DATA/Library/Application Support/settings.json"
xcrun simctl spawn "$SIM" "$OUT/Probe.app/Probe" 62 > "$OUT/probe.txt" 2>&1 &
PROBE=$!
sleep 4; xcrun simctl launch "$SIM" $ID
sleep 8; xcrun simctl io "$SIM" screenshot "$OUT/playing.png"
xcrun simctl launch "$SIM" com.apple.Preferences
sleep 40; BACK=$(grep -c second "$OUT/probe.txt") || true
xcrun simctl io "$SIM" screenshot "$OUT/behind-settings.png"
wait $PROBE || true
cat "$OUT/probe.txt"
# The last 10 seconds before the end of the 40: everything must still arrive.
sed -n "$((BACK - 9)),${BACK}p" "$OUT/probe.txt" | awk -F'[ ,]+' '{ sent += $4; heard += $6 } END {
  print "In the background, after 30 seconds: sent " sent ", heard " heard; exit !(sent > 0 && heard >= sent * 0.98) }'
