# Termolume • Notices
Concept and project direction by Giulio Nicolai. Developed with AI assistance. Independent project, not endorsed by Guide. Brand assets accompany the project under its license.

- Original application source and binaries under GPL-3.0-only. See LICENSE. Go runtime terms in GO-LICENSE.
- External FFmpeg runs as a separate process. No FFmpeg distribution included. Keep matching source and notices available for any separate third-party software you choose to redistribute. [FFmpeg legal information](https://ffmpeg.org/legal.html)
- Thanks to [nacl-dev/NoxVision](https://github.com/nacl-dev/NoxVision) for public camera protocol interoperability references. Relevant Kotlin files in app/src/main/java/com/noxvision/app are CameraSettings, CameraApiClient and GuideControlFrames. The client implements the wire formats in Go. No NoxVision app, artwork or model files are bundled.
- RTSP over TCP uses the camera hotspot. Optional HTTP calls for readback and explicit remote controls target 192.168.42.1. No discovery, account, analytics or cloud storage. Use on your own local device network.
- The Windows executable is unsigned. The SHA256 is for file verification, not proof of publisher identity.

### Optional AI
Setup-AI.cmd installs a separate Python environment. LiteRT and NumPy are downloaded from PyPI. Their licenses accompany the installed packages. The installer fetches the external NoxVision detect.tflite model at revision dc446b5c121a3cd8341cc8f003415828b26feafa and checks the four labels against labelmap.txt. No weights or third-party Python distributions are bundled. The repository lists MIT for the app. A separate license for the training data and weights has not been verified. Review upstream terms before redistributing models. The label ordering and model interface were checked against NoxVision's ThermalObjectDetector.kt.
https://github.com/nacl-dev/NoxVision/tree/dc446b5c121a3cd8341cc8f003415828b26feafa/app/src/main/assets
https://pypi.org/project/ai-edge-litert/2.5.0/

### Optional wildlife model
BAMBI Wildlife MOT, NavidGh (Navid-alt/BAMBI_MOT). YOLO26-s 640 weights, unmodified, downloaded separately by Setup-Fauna.cmd. Checkpoint license CC BY-NC 4.0, non-commercial use only. This license is separate from the application license. No third-party weights, Ultralytics or PyTorch packages are bundled.
https://huggingface.co/NavidGh/BambiMot
https://github.com/Navid-alt/BAMBI_MOT
https://creativecommons.org/licenses/by-nc/4.0/
https://github.com/ultralytics/ultralytics

MegaDetector V6 Compact (MDV6-yolov10-c), Microsoft AI for Good Lab.
https://github.com/microsoft/MegaDetector
Setup-Ground.cmd separately downloads unofficial FP16 LiteRT conversions by Valen-Peregrine (AGPL-3.0). Weights are not included. No endorsement implied.
https://huggingface.co/Valen-Peregrine/mdv6-tflite/tree/b3f30dd3b6953216f7cc311d5aea11a5400eacde

Optional SpeciesNet 4.0.3a crop classifier, Google CameraTrapAI, ONNX adaptation by mgranberry (Apache-2.0). Setup-Species.cmd downloads weights and labels separately. Not endorsed by the authors.
https://github.com/google/cameratrapai
https://huggingface.co/mgranberry/speciesnet-v4.0.3a-nhwc-uint8-onnx/tree/24a80c4bdc4be59631e9ad3a7d9e54bb0627d83a

### Regional data
ranges.tsv is a modified summary of Google's CameraTrapAI SpeciesNet v4.0 label and geofence data, distributed under Apache 2.0 (see SPECIESNET-LICENSE). A bit mask indicates a match in at least one selected country or territory. Bit 1 is Europe, bit 2 is North America. Missing matches are omitted. Labels follow the ONNX export. Same-name records are combined. These broad presets are approximate. They do not verify presence at a location.
https://github.com/google/cameratrapai/tree/8b42dd027d26946a08c35bdc8cd75fe72dd314cd/data/model_package/4.0
