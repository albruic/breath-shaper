#!/bin/sh
# Compares Engine.swift with the Go version, on random settings, messages and Bluetooth packets.
# Needs Go, Python and Swift (Xcode has it). Works on a Mac and on Linux; no iPad needed.
set -e
cd "$(dirname "$0")"
B=${TMPDIR:-/tmp}/breath-shaper-parity
rm -rf "$B"; mkdir -p "$B"
cp ../../app/engine.go ../../app/blemidi.go ../../app/go.mod parity/main.go "$B/"
(cd "$B" && go build -o go-version .)
swiftc -O -o "$B/swift-version" ../BreathShaper/Engine.swift parity/main.swift
for seed in 1 2 3 4 5 6 7 8; do
  python3 ../../android/test/parity/script.py $seed 50000 > "$B/script.txt"
  python3 parity/bluetooth.py $seed 20000 >> "$B/script.txt"
  "$B/go-version" < "$B/script.txt" > "$B/go.txt"
  "$B/swift-version" < "$B/script.txt" > "$B/swift.txt"
  cmp "$B/go.txt" "$B/swift.txt"
done
echo "Same output as the Go version: $(grep -vc = "$B/go.txt") messages in the last of 8 runs"
