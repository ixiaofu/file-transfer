#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
export COPYFILE_DISABLE=1
sdk="${ANDROID_HOME:?set ANDROID_HOME}"
bt="$sdk/build-tools/35.0.0"
jar="$sdk/platforms/android-35/android.jar"
work=$(mktemp -d)
mkdir -p "$work"/{classes,dex,assets,lib/arm64-v8a}
if [[ ${REBUILD_CORE:-0} = 1 ]];then bash build-core.sh;fi
cp Core/arm64-v8a/libtransfer.so "$work/lib/arm64-v8a/"
cp -R artwork/icons "$work/assets/"
for group in device file folder effects brand;do mkdir -p "$work/assets/$group";cp design/concepts/slices/$group/[a-z]*.png "$work/assets/$group/";done
cp THIRD_PARTY.txt "$work/assets/"
"$bt/aapt2" compile --dir res -o "$work/res.zip"
"$bt/aapt2" link -I "$jar" -o "$work/raw.apk" --manifest AndroidManifest.xml -A "$work/assets" "$work/res.zip"
javac -encoding UTF-8 --release 11 -classpath "$jar:libs/*" -d "$work/classes" *.java
jar cf "$work/app.jar" -C "$work/classes" .
"$bt/d8" --min-api 30 --lib "$jar" --output "$work/dex" "$work/app.jar" libs/*.jar
(cd "$work";cp dex/classes.dex .;zip -q raw.apk classes.dex;zip -q raw.apk lib/arm64-v8a/libtransfer.so)
"$bt/zipalign" -f 4 "$work/raw.apk" "$work/aligned.apk"
key="${FT_DEBUG_STORE:-$HOME/.android/debug.keystore}"
if [[ ! -f "$key" ]];then
 mkdir -p "$(dirname "$key")"
 keytool -genkeypair -keystore "$key" -storepass android -keypass android -alias androiddebugkey -keyalg RSA -keysize 2048 -validity 10000 -dname "CN=Android Debug,O=Android,C=US"
fi
"$bt/apksigner" sign --ks "$key" --ks-key-alias androiddebugkey --ks-pass pass:android --key-pass pass:android --out FileTransfer.apk "$work/aligned.apk"
"$bt/apksigner" verify --verbose FileTransfer.apk
