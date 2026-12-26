# Termolume Android 0.6.1 alpha

[Download APK](https://termolume.giulionicolai.chatgpt.site/android-061) · [SHA-256](SHA256.txt) · [Guida in italiano](IT.md) · [Windows](../README.md)

Android 10+ on ARM64. The app is in Italian. The tested camera family is represented by the Guide TE425S APEX with a fixed stream at `rtsp://192.168.42.1:8554/video`.

**[Watch the Android field test · 14 s](https://termolume.giulionicolai.chatgpt.site/#video)** · [MP4](https://termolume.giulionicolai.chatgpt.site/termolume-android.mp4)

Two people walk away from the TE425S APEX as the palette switches from Red Hot to Iron. The recording also shows where tracking struggles. Boxes sometimes overlap and IDs can change.

<a href="../docs/android-live.jpg"><img src="../docs/android-live.jpg" alt="Termolume Android · 1×" width="225"></a> <a href="../docs/android-zoom.jpg"><img src="../docs/android-zoom.jpg" alt="Termolume Android · 2×" width="225"></a>

## Start a stream

1. Install the APK while online. You can update the distributed 0.6 build in place.
2. **Casa** includes person, dog and cat detection. For **Fauna**, download MegaDetector and optionally SpeciesNet while still online. The classifier self-test uses blank frames and only checks model execution.
3. Close TargetIR, enable the monocular hotspot and join it from Android. Keep the connection without internet. Tap **Connetti**. Auto-connect requires an active hotspot and an existing Wi-Fi connection.
4. Tap the video for fullscreen. Rotate the phone to move the controls to the right. Select **AI → Rilevamento in diretta** for local inference. Scores are model outputs and can be misleading on thermal images.
5. The white button saves PNG photos to `Pictures/Termolume`. The coral button starts a silent MP4 in `Movies/Termolume`. Tap the timer to stop. Keep the viewer in the foreground.

## Build from source

From the repository root run `bash android/build.sh`. The output is `android/Termolume-local.apk`.

Run ./build.sh on Linux with Java 21, keytool, curl, zip, unzip, sha256sum and ANDROID_HOME containing platform 35 and build-tools 35.0.0. Each local build uses a different disposable signing key. This version can coexist with 0.1, 0.2 and 0.3. The distributed alpha uses the same package as 0.4.1. A local rebuild signed with a different key requires removing that installation first. This package is independent from TargetIR.

Termolume code GPL-3.0-only. See LICENSE. The build downloads Eclipse ECJ 3.39.0 for compilation and bundles VideoLAN LibVLC Android 3.6.5 with its native libraries. See https://repo.maven.apache.org/maven2/org/videolan/android/libvlc-all/3.6.5/ and https://code.videolan.org/videolan/vlc-android for upstream sources and licenses. LibVLC revision 4cbf73c397, Android bindings revision 965e864. No endorsement by Guide or VideoLAN.

## Local detection
LiteRT 1.4.0, Google, Apache-2.0 (https://github.com/google-ai-edge/LiteRT). The MegaDetector model is not bundled. Optional MegaDetector V6 Compact from Microsoft AI for Good, unofficial LiteRT FP16 conversion by Valen-Peregrine (AGPL-3.0). https://huggingface.co/Valen-Peregrine/mdv6-tflite/tree/b3f30dd3b6953216f7cc311d5aea11a5400eacde
The SHA-256 in Vision.java is mandatory for download and local import. Frames stay on device. No telemetry. No affiliation with the model authors.
Run BoxesTest with the Java classpath containing Boxes.java compiled into the same package. It runs synthetic tests without assets. An optional first argument accepts the raw float32 little-endian [1,7,8400] output of the specific three-animal test frame (not distributed).

## 0.4.1 experimental thermal preprocessing
Auto checks for orange and purple colors. Ferro maps the green channel to grayscale with gamma 2.2 for inference. Originale retains the original palette. The prudent filter drops boxes above 82% of image area and requires vehicle scores of 80% or higher on two consecutive overlapping detections. No relabeling. Both filters can miss real subjects. Disable the filter and select Originale for comparison. No changes to camera settings or video colors. Class labels remain Animal, Person, Vehicle.

## 0.5 experimental species suggestions
Use AI with an Internet connection before joining the camera hotspot. After MegaDetector is installed, download SpeciesNet (224,020,918 bytes) and keep the app open, or import model.onnx through the picker. Both paths verify SHA-256. The download is optional. Enable detection, Animals and species. Images stay on device. The model runs on one crop at a time on its own thread. The live label is added to annotated PNG/MP4 output if enabled.

The top result must be in assets/species-it.tsv, and in the selected region for Europe. Mondo disables geographic filtering but retains the Italian shortlist. Agreement on two of three classifications at >=35% within 5 seconds on the same ID is required. Suppressed labels are never replaced with a lower-ranked guess. Species suggestions expire after 3 seconds. Tracking IDs can change or swap. Scores are model outputs, not calibrated probabilities. Thermal images can yield blank, incorrect or unstable results. No wildlife or safety decisions should depend on them.

Microsoft ONNX Runtime Android 1.21.0 (MIT, ORT-LICENSE), https://github.com/microsoft/onnxruntime/tree/v1.21.0 . Optional SpeciesNet 4.0.3a from Google CameraTrapAI, ONNX adaptation and labelmap.txt by mgranberry, https://huggingface.co/mgranberry/speciesnet-v4.0.3a-nhwc-uint8-onnx/tree/24a80c4bdc4be59631e9ad3a7d9e54bb0627d83a . Model weights are not bundled. ranges.tsv is a modified summary of the regional data in Google's CameraTrapAI project, https://github.com/google/cameratrapai/tree/8b42dd027d26946a08c35bdc8cd75fe72dd314cd/data/model_package/4.0 (Apache 2.0, SPECIESNET-LICENSE). Bit 1 indicates presence in at least one European territory. This approximation does not request or determine the user's location.

## 0.5.2 crash containment
Species suggestions start disabled on every fresh Activity launch. Installed weights remain available. AI > Test SpeciesNet runs two blank images without the camera in the private :species process. The test only checks model execution, without validating accuracy or the live stream. The camera viewer sends a single crop at a time through Android SharedMemory. No crops are written to disk by classification. A worker failure or timeout suspends classification and displays the last stage locally. Other causes of crashes and process-wide OS memory pressure are still possible. The new ONNX session uses basic optimization, one inference thread and reusable buffers. The standard detector remains in the viewer.
Android 0.5.2 pins ORT 1.21.0 to avoid the KleidiAI SME2 path implicated in an ARM64 crash. Use the verified SpeciesNet model only.

## 0.5.3 Casa (default) and Fauna
Choose AI > Casa and turn on live detection. The bundled YOLOv10n model is independent of the optional downloads above. The default 35% cutoff applies to Casa. COCO IDs 0, 16 and 15 map to Persona, Cane and Gatto. The private :home process uses ONNX Runtime 1.21.0. Input is centered on a grey 640 square at 384 pixels on the longest edge. Auto/Ferro in Casa uses inverted red with an optional green retry on empty frames or weak horizontal person detections. In other palettes it uses grayscale. This is a general-purpose model evaluated experimentally on a few thermal screenshots with existing overlays. Ambiguous poses, overlapping subjects and wildlife can be misclassified. Scores are not probabilities. Choose Fauna for MegaDetector and SpeciesNet. Test on your own camera before relying on results.

Bundled asset assets/home.onnx is unmodified from https://huggingface.co/onnx-community/yolov10n/resolve/main/onnx/model.onnx (SHA256 a77dd863933f184a19e84361c64b788228a7c7dacc2c78939239a96ad3efca3b). YOLOv10 authors and ONNX Community, AGPL-3.0, see YOLO-LICENSE. Training and export source https://github.com/THU-MIG/yolov10 . No personal test frames are bundled.

## 0.6 Android controls
Tap the preview to hide or restore the controls. Rotate to move the controls to the right rail, which scrolls on short screens. Use the moon for red controls. The six gradient shortcuts and Zoom send commands to the connected viewer. Highlighting indicates the last accepted command, not the current hardware state. The white button takes a still. The coral button starts or stops recording. Swipe down on the handle, tap outside or use Back to dismiss a panel. AI keeps the Casa and Fauna profiles and separates the image settings under Palette e filtro prudente. App > Riempi schermo changes VLC's presentation only. The default keeps the entire frame. The build downloads and verifies the Casa weights before packaging them inside the APK.

## 0.6.1 Layout adjustments
Offline mode shows Wi-Fi setup and keeps the AI and app preferences available. Battery, shutter, video, palette shortcuts and zoom appear when VLC reports video output. The Visore sheet uses two columns with separate swatches and labels, numeric controls and extra available height. Very small windows and large text may still require scrolling.
