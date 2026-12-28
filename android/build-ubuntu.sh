#!/bin/sh
# Builds the Android app with the tools that Ubuntu packages, without Google's SDK:
#   sudo apt install aapt apksigner zipalign dalvik-exchange libandroid-23-java \
#                    android-framework-res libjavassist-java openjdk-21-jdk-headless
# Play Protect blocks apps that target an Android more than 2 versions older than the phone:
# raise TARGET (and targetSdk in app/build.gradle) every year, after reading what changes.
# Usage: sh build-ubuntu.sh [keystore password-file]
# Without a keystore the app is signed with a throw-away key: such builds cannot update each other.
# With Google's SDK, use Gradle instead (see README.md).
set -e
cd "$(dirname "$0")"
B=build/ubuntu; SRC=app/src/main
API=/usr/share/java/com.android.android-23.jar
RES=/usr/share/android-framework-res/framework-res.apk
MIN=26 TARGET=36
rm -rf $B; mkdir -p $B/res $B/gen $B/api $B/classes $B/assets $B/tools

cp ../app/ui/index.html $B/assets/
aapt2 compile --dir $SRC/res -o $B/res.zip
# Gradle takes the package name from build.gradle, aapt2 from the manifest
sed 's|<manifest |<manifest package="io.github.albruic.breathshaper" |' $SRC/AndroidManifest.xml > $B/AndroidManifest.xml
aapt2 link -I $RES --manifest $B/AndroidManifest.xml --min-sdk-version $MIN --target-sdk-version $TARGET \
  -A $B/assets --java $B/gen -o $B/app.apk $B/res.zip

# The API to compile against: Android 6 from Ubuntu plus the newer methods we use
javac -nowarn -cp /usr/share/java/javassist.jar -d $B/tools tools/NewerApi.java
java -cp $B/tools:/usr/share/java/javassist.jar NewerApi $API $B/api
javac -nowarn -Xlint:all,-options,-deprecation,-serial -g -source 8 -target 8 -bootclasspath $B/api:$API \
  -d $B/classes $(find $SRC/java $B/gen -name '*.java')

dalvik-exchange --dex --min-sdk-version=$MIN --output=$B/classes.dex $B/classes
(cd $B && zip -q -X app.apk classes.dex)
zipalign -f 4 $B/app.apk $B/aligned.apk

OUT=build/BreathShaper.apk
if [ -n "$1" ]; then
  apksigner sign --ks "$1" --ks-pass "file:$2" --out $OUT $B/aligned.apk
else
  rm -f $B/debug.p12
  keytool -genkeypair -keystore $B/debug.p12 -storepass android -alias debug -keyalg RSA -keysize 2048 \
    -validity 10000 -dname "CN=Breath Shaper test build" 2>/dev/null
  apksigner sign --ks $B/debug.p12 --ks-pass pass:android --out $OUT $B/aligned.apk
fi
rm -f $OUT.idsig
apksigner verify --min-sdk-version $MIN $OUT
echo "Built android/$OUT"
