#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
src="$PWD"
sdk="${ANDROID_HOME:?Set ANDROID_HOME to the Android SDK path}"
tools="$sdk/build-tools/35.0.0"
platform="$sdk/platforms/android-35/android.jar"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
curl -fsSL https://repo.maven.apache.org/maven2/org/videolan/android/libvlc-all/3.6.5/libvlc-all-3.6.5.aar -o vlc.aar
curl -fsSL https://repo.maven.apache.org/maven2/org/eclipse/jdt/ecj/3.39.0/ecj-3.39.0.jar -o ecj.jar
echo '6a15a1f7acd0738a31acce0c7e5eb6f5f340b62e6b64d8f83df547da56a44b47  vlc.aar' | sha256sum -c -
echo '01f5a92ac19bb2b3bf85e295a68f2c73c264369109158b566ce9b490af982948  ecj.jar' | sha256sum -c -
unzip -q vlc.aar -d vlc
mkdir -p build/classes build/lib
cp -r vlc/jni/arm64-v8a build/lib/
for part in litert litert-api; do
  curl -fsSL "https://dl.google.com/dl/android/maven2/com/google/ai/edge/litert/$part/1.4.0/$part-1.4.0.aar" -o "$part.aar"
done
echo '6308d3789d7905d36f7aa98111295dde3e57f094f16b76794d5c41f1e1919865  litert-api.aar' | sha256sum -c -
echo '54b567572cb2d1295571c785198f87597809cbf22d6cb8acfeac23869041887d  litert.aar' | sha256sum -c -
for part in litert litert-api; do unzip -q "$part.aar" -d "$part"; done
cp litert/jni/arm64-v8a/*.so build/lib/arm64-v8a/
curl -fsSL https://repo.maven.apache.org/maven2/com/microsoft/onnxruntime/onnxruntime-android/1.21.0/onnxruntime-android-1.21.0.aar -o ort.aar
echo '8b675e9680b8cc02dca706a5e3b4e35cc8506de5bdf206fdae68081cbd804414  ort.aar' | sha256sum -c -
unzip -q ort.aar -d ort
cp ort/jni/arm64-v8a/*.so build/lib/arm64-v8a/
cp "$src"/assets/* vlc/assets/
curl -fsSL https://huggingface.co/onnx-community/yolov10n/resolve/main/onnx/model.onnx -o vlc/assets/home.onnx
echo "a77dd863933f184a19e84361c64b788228a7c7dacc2c78939239a96ad3efca3b  vlc/assets/home.onnx" | sha256sum -c -
"$tools/aapt" package -f -M "$src/AndroidManifest.xml" -S "$src/res" -S vlc/res -A vlc/assets -I "$platform" -m -J build --extra-packages org.videolan -F raw.apk
java -jar ecj.jar -8 -proc:none -nowarn -classpath "$platform:vlc/classes.jar:litert/classes.jar:litert-api/classes.jar:ort/classes.jar" -d build/classes "$src"/src/*.java $(find build -name R.java)
(cd build/classes; zip -qr ../app.jar .)
"$tools/d8" --min-api 29 --lib "$platform" --output build build/app.jar vlc/classes.jar litert/classes.jar litert-api/classes.jar ort/classes.jar
(cd build; zip -q -9 -r ../raw.apk classes.dex lib)
"$tools/zipalign" -f -P 16 4 raw.apk aligned.apk
out="$src/Termolume-local.apk"
keytool -genkeypair -keystore "$tmp/test.p12" -alias test -storepass changeit -keyalg RSA -keysize 3072 -dname 'CN=Local disposable test' -validity 3650
"$tools/apksigner" sign --ks test.p12 --ks-pass pass:changeit --out "$out" aligned.apk
"$tools/apksigner" verify --verbose "$out"
