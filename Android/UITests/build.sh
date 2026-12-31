#!/bin/bash
set -eu
cd "$(dirname "$0")/.."
bt="$ANDROID_HOME/build-tools/35.0.0"
android="$ANDROID_HOME/platforms/android-35/android.jar"
dir=$(mktemp -d)
javac -encoding UTF-8 --release 11 -cp "$android:libs/*" -d "$dir" *.java UITests/Pairing.java
"$bt/d8" --min-api 30 --lib "$android" --output "$dir" "$dir"/com/lywildcard/filetransfer/Pairing*.class
"$bt/aapt2" link -I "$android" -o "$dir/qa.apk" --manifest UITests/AndroidManifest.xml
(cd "$dir";zip -q qa.apk classes.dex)
"$bt/apksigner" sign --ks "${FT_DEBUG_STORE:-$HOME/.android/debug.keystore}" --ks-pass pass:android --out "${1:-$dir/test.apk}" "$dir/qa.apk"
