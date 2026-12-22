<img src="termolume.svg" width="72" alt="Termolume">

# Termolume · 0.13 beta

**Direct thermal video on Windows** for the Guide TE425S APEX. Connect your PC to the monocular hotspot, watch the live stream and save footage without a phone. An independent open-source project conceived by **Giulio Nicolai**.

[Italiano](docs/IT.md) · [English](docs/EN.md) · [Compatibility](COMPATIBILITY.md) · [Report an issue](https://github.com/gnicolai/Termolume/issues/new/choose)


[Download Windows x64](https://termolume.giulionicolai.chatgpt.site/Termolume-0.13-Windows-x64.zip) · [Project website](https://termolume.giulionicolai.chatgpt.site/)

## Wildlife in 0.13

Use **Open file** to test a recording before connecting the camera. For local detection install Python 3.12 x64 and run **Setup-Ground.cmd**. For optional species suggestions also run **Setup-Species.cmd**. Setup downloads third-party dependencies and weights. Once installed, processing stays on your PC.

- Choose **AI → MegaDetector → Adaptive** to switch between 320 and 640 pixels during playback. Fast and Quality remain available.
- **Region** cycles through World, Europe and North America. The live overlay hides out-of-region results without guessing a substitute. Region is stored locally. No location access is requested.
- A species name with a question mark requires agreement across at least two of the last three classifications for a track. The MD score refers to detection. Neither score is a calibrated probability. Thermal imagery can produce confident errors.
- Press **C** to inspect raw predictions or prepare a reviewed sample. Recordings include the visible tracking overlay.

## Start here

1. On Windows 10 or 11 x64, open PowerShell and run `winget install --id Gyan.FFmpeg -e`. Alternatively, install a [Windows build of FFmpeg](https://ffmpeg.org/download.html) with libx264 and add the folder containing ffmpeg.exe to your PATH.
2. Reopen PowerShell and run `ffmpeg -version`. If you see the version number, extract the Termolume ZIP.
3. Close other camera viewers. Enable Wi-Fi on the monocular and connect the PC to its hotspot, even if Windows reports no Internet access.
4. Open Termolume.exe, select **EN** and click **Connect**. Press F11 to toggle fullscreen.

## What's included
- Press C to review detections, annotate subjects and save a local ZIP with PNG, YOLO and JSON.
- Optional local AI with Python 3.12, LiteRT and MegaDetector V6 Compact (Setup-Ground.cmd). BAMBI is for optional diagnostic comparison only (non-commercial weights). See docs for setup and limitations.
- Tray icon, red mode (N), optional Windows Wi-Fi profile, private camera IPv4 and automatic motion clips. See docs for limitations.


- Live RTSP over TCP, decoded fps, maximum sampled frame gap, automatic reconnection and retry count.
- PNG snapshots, silent MP4 recording and an optional rolling replay of up to 30, 60 or 120 seconds.
- Six local palette simulations on the same frozen frame, preview denoising and three local presets.
- Opt-in camera controls and manual readback. A missing value means the camera did not supply a recognized field. Gray-level recoloring cannot recover temperatures.
- A local media list, language preference and a text report you can review before sharing. No account or automatic uploads.

**Status** · One owner reported successful direct streaming and controls on a TE425S during development. The 0.13 Windows build awaits hardware confirmation. The new features were tested separately with synthetic data and a thermal still on Linux. No affiliation with Guide. Do not rely on the display for safety-critical decisions.

## Build and verification

The icon resource is included. To regenerate it from logo.png use Python 3 and Go on the build host with `python icon.py` before cross-compiling.

Go 1.26.5, standard library only. On Windows x64 run

```powershell
go build -trimpath -buildvcs=false -ldflags="-s -w -H windowsgui" -o Termolume.exe .
```

On Linux add GOOS=windows GOARCH=amd64 before the build command. For tests run `go test -buildvcs=false -v .` on Linux with ffmpeg, ffprobe and libx264. The integration test creates a temporary loopback RTSP source. Tests do not write to the physical device.

Check the Windows executable with `Get-FileHash .\Termolume.exe -Algorithm SHA256` and compare against [SHA256.txt](SHA256.txt). This beta is unsigned. Respect OS warnings and review or build the sources if necessary.

## Licensing and acknowledgements

Termolume is distributed under [GPL-3.0-only](LICENSE). See [GO-LICENSE](GO-LICENSE) for the Go runtime. The application launches a separate FFmpeg process. No FFmpeg binary is redistributed. Protocol interoperability references, third-party notices and distribution notes are in [NOTICE.md](NOTICE.md).

### Optional AI development
Copy the ai folder and the Setup scripts beside the executable. No weights are included. Run python tests/check_cpu.py with NumPy. For the Go integration test on Linux create a disposable directory and copy ai/detect.py into it. Create a Python 3.12 virtual environment called venv there, install ai-edge-litert 2.5.0 and numpy 2.3.5. With flatbuffers, numpy and tflite available run python tests/fixture.py /path/to/disposable/detect.tflite and set TEST_LITERT_DIR to the absolute disposable directory before running Go tests. Never use the fixture as a detection model.
