#!/bin/sh
# Tests that need no phone: the processing against the Go version, and the connections on a fake
# Android. Needs Go, a JDK, Python and: sudo apt install libandroid-json-java
set -e
cd "$(dirname "$0")"
B=../build/test; JSON=/usr/share/java/com.android.json.jar; SRC=../app/src/main/java/io/github/albruic/breathshaper
rm -rf $B; mkdir -p $B/classes $B/go
javac -nowarn -cp $JSON -d $B/classes $(find fake-android java -name '*.java') \
  $SRC/Engine.java $SRC/Hub.java $SRC/Sender.java $SRC/VirtualDevice.java $SRC/CrashReport.java
cp ../../app/engine.go ../../app/go.mod parity/main.go $B/go/
(cd $B/go && go build -o parity .)
for seed in 1 2 3 4 5 6 7 8; do
  python3 parity/script.py $seed 50000 > $B/script.txt
  $B/go/parity < $B/script.txt > $B/go.txt
  java -cp $B/classes:$JSON io.github.albruic.breathshaper.Parity < $B/script.txt > $B/java.txt
  cmp $B/go.txt $B/java.txt
done
echo "Same output as engine.go: $(grep -vc = $B/go.txt) messages in the last of 8 runs"
java -cp $B/classes:$JSON io.github.albruic.breathshaper.HubTest
