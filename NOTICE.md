# Termolume • Notices
Concept and project direction by Giulio Nicolai. Developed with AI assistance. Independent project, not endorsed by Guide. Brand assets accompany the project under its license.

- Original application source and binaries under GPL-3.0-only. See LICENSE. Go runtime terms in GO-LICENSE.
- External FFmpeg runs as a separate process. No FFmpeg distribution included. Keep matching source and notices available for any separate third-party software you choose to redistribute. [FFmpeg legal information](https://ffmpeg.org/legal.html)
- Thanks to [nacl-dev/NoxVision](https://github.com/nacl-dev/NoxVision) for public camera protocol interoperability references. Relevant Kotlin files in app/src/main/java/com/noxvision/app are CameraSettings, CameraApiClient and GuideControlFrames. The client implements the wire formats in Go. No NoxVision app, artwork or model files are bundled.
- RTSP over TCP uses the camera hotspot. Optional HTTP calls for readback and explicit remote controls target 192.168.42.1. No discovery, account, analytics or cloud storage. Use on your own local device network.
- The Windows executable is unsigned. The SHA256 is for file verification, not proof of publisher identity.
