<img src="termolume.svg" width="72" alt="Termolume">

# Termolume

**Watch and record thermal video from a Guide TE425S APEX over Wi-Fi.** Connect directly from a Windows PC or an Android phone. Save a sighting, adjust the camera and optionally run detection on your own device.

| Platform | Download | Getting started |
| --- | --- | --- |
| Android 10+ · ARM64 | [0.6.1 alpha · APK](https://termolume.giulionicolai.chatgpt.site/android-061) | [Italiano](android/IT.md) · [English and build instructions](android/README.md) · [SHA-256](android/SHA256.txt) |
| Windows 10/11 · x64 | [0.13 beta · ZIP](https://termolume.giulionicolai.chatgpt.site/Termolume-0.13-Windows-x64.zip) | [Italiano](docs/IT.md) · [English](docs/EN.md) · [Checksums](SHA256.txt) |

[Website](https://termolume.giulionicolai.chatgpt.site/) · [Compatibility](COMPATIBILITY.md) · [Report an issue](https://github.com/gnicolai/Termolume/issues/new/choose)

## Android in the field

**[Watch the Android field test · 14 s](https://termolume.giulionicolai.chatgpt.site/#video)** · [MP4](https://termolume.giulionicolai.chatgpt.site/termolume-android.mp4)

Two people walk away from the TE425S APEX as the palette switches from Red Hot to Iron. The recording also shows where tracking struggles. Boxes sometimes overlap and IDs can change.

<a href="https://termolume.giulionicolai.chatgpt.site/#video"><img src="docs/android-poster.jpg" alt="Watch two people tracked in the Iron palette" width="404"></a> <a href="docs/android-live.jpg"><img src="docs/android-live.jpg" alt="Termolume Android · 1×" width="170"></a> <a href="docs/android-zoom.jpg"><img src="docs/android-zoom.jpg" alt="Termolume Android · 2×" width="170"></a>

Install the APK while online. Close TargetIR, turn on the monocular hotspot and join it from Android. Stay connected when Android reports no internet. Tap **Connetti**. The app interface is in Italian.

- Tap the picture for fullscreen or rotate the phone to put controls on the right. Change palettes, adjust zoom and switch to red controls with the moon icon.
- Save PNG photos and silent MP4 clips, with optional tracking overlays. Keep the app in the foreground.
- **Casa** includes person, dog and cat detection. For **Fauna**, download MegaDetector before joining the hotspot. SpeciesNet is an optional additional download for species suggestions. Thermal imagery can produce confident mistakes.

[Android source, build script and tests](android/) · [Download the Android source ZIP](https://termolume.giulionicolai.chatgpt.site/Termolume-Android-0.6.1-source.zip)

## Windows on a larger screen

By the time you press Record, the animal you spotted may already be back in the trees. Turn on **Replay** before you start watching and you can save the moments leading up to a sighting. Later, open the clip in Termolume, freeze a frame and compare how the animal stands out against the background in six different palettes.

Termolume is an independent open-source project by **Giulio Nicolai**. You can use it with a monocular or work entirely with saved footage. Video and optional AI processing stay on your PC. There are no accounts or automatic uploads.

![Termolume desktop showing three tracked animals and the AI controls](docs/desktop.svg)

*Windows interface in 0.12 beta. This AI-generated test scene shows three animal detections. Only the deer has a species suggestion in this frame.*

## Windows features

| Feature | How it works |
| --- | --- |
| Live view | Stream over RTSP/TCP with automatic reconnection. Monitor frame rate, frame gaps and retries. Press **F11** for fullscreen or **N** for red night mode. |
| Camera controls | Enable device controls and read back available settings. Support varies by firmware. Auto-connect can use a saved Windows Wi-Fi profile once the hotspot is on. |
| Recording | Take PNG snapshots, record silent MP4 video or save the last 30, 60 or 120 seconds of replay. Available memory can shorten the replay window. |
| Event clips | With a stationary camera, trigger clips on motion. With AI enabled, you can trigger clips after two consecutive detections of the same class. |
| Studio and Gallery | Browse captures, compare palettes, preview noise reduction and save three local presets. Recoloring a video cannot recover temperature readings. |
| Review | Press **C** to inspect predictions, draw boxes and label subjects. Export a local ZIP with clean PNG images, YOLO annotations and JSON metadata. |

## Get started on Windows 10 or 11 x64

1. Install FFmpeg from PowerShell with `winget install --id Gyan.FFmpeg -e`. Alternatively, install a [Windows build of FFmpeg](https://ffmpeg.org/download.html) with libx264 and add the folder containing `ffmpeg.exe` to your PATH.
2. Reopen PowerShell and run `ffmpeg -version` to check the installation.
3. Extract the Termolume ZIP, open `Termolume.exe` and choose English or Italian. The beta is unsigned. See [Build and verification](#build-and-verification) for checksum instructions.

**Try a recording first.** Click **Open file** or press **Ctrl+O** to load a video or photo. You can also paste a screenshot with **Ctrl+V**. No camera or AI setup is needed.

**Connect your monocular.** Close other camera viewers, enable Wi-Fi on the monocular and join its hotspot from Windows. Stay connected even if Windows reports no Internet access. Click **Connect** in Termolume.

## Wildlife detection and species suggestions on Windows

![European region test with Italian labels for a red deer and a rabbit, plus a generic animal label](docs/europe.svg)

*0.13 beta overlay on a synthetic test scene with Europe selected. The middle subject keeps the generic “Animale” label. These examples illustrate the interface and do not measure accuracy on real thermal footage.*

Install Python 3.12 x64 and run `Setup-Ground.cmd` while online. For species suggestions, also run `Setup-Species.cmd`. These scripts download third-party dependencies and model weights.

- **MegaDetector V6 Compact** detects animals, people and vehicles. Choose **AI → MegaDetector → Adaptive** to alternate between 320 and 640 pixels, or pick **Fast** or **Quality** for a fixed size.
- **SpeciesNet** suggests a name when at least two of the last three classifications for a track agree within five seconds at a score of 35% or higher. A question mark flags the suggestion. The MD score measures detection separately. Neither score is a calibrated probability.
- **Region** cycles through World, Europe and North America. The filter hides out-of-region suggestions and keeps the animal label. It uses no GPS and may miss rare or introduced species.

Visible tracking labels are included in snapshots, recordings and replay. Stop AI before capturing clean footage. BAMBI remains available for diagnostic comparisons only under non-commercial weight terms.

## Compatibility and feedback

One owner reported successful direct streaming and controls on a TE425S during development. The 0.13 Windows build awaits hardware confirmation. The new features were tested separately with synthetic data and a thermal still on Linux. No affiliation with Guide. Do not rely on the display for safety-critical decisions.

Tried another model or firmware? Check the [compatibility notes](COMPATIBILITY.md) and [share your results](https://github.com/gnicolai/Termolume/issues/new/choose). Include the model, firmware and which controls worked. Review any diagnostic report before sharing it.

## Build and verification

The icon resource is included. To regenerate it from logo.png use Python 3 and Go on the build host with `python icon.py` before cross-compiling.

Go 1.26.5, standard library only. On Windows x64 run

```powershell
go build -trimpath -buildvcs=false -ldflags="-s -w -H windowsgui" -o Termolume.exe .
```

On Linux add GOOS=windows GOARCH=amd64 before the build command. For tests run `go test -buildvcs=false -v .` on Linux with ffmpeg, ffprobe and libx264. The integration test creates a temporary loopback RTSP source. Tests do not write to the physical device.

Check the Windows executable with `Get-FileHash .\Termolume.exe -Algorithm SHA256` and compare against [SHA256.txt](SHA256.txt). This beta is unsigned. Respect OS warnings and review or build the sources if necessary.

## Licensing and acknowledgements

Termolume is distributed under [GPL-3.0-only](LICENSE). Android dependencies and model licenses are listed in [android](android/README.md). See [GO-LICENSE](GO-LICENSE) for the Go runtime. The application launches a separate FFmpeg process. No FFmpeg binary is redistributed. Protocol interoperability references, third-party notices and distribution notes are in [NOTICE.md](NOTICE.md).

### Optional Windows AI development
Copy the ai folder and the Setup scripts beside the executable. No weights are included. Run python tests/check_cpu.py with NumPy. For the Go integration test on Linux create a disposable directory and copy ai/detect.py into it. Create a Python 3.12 virtual environment called venv there, install ai-edge-litert 2.5.0 and numpy 2.3.5. With flatbuffers, numpy and tflite available run python tests/fixture.py /path/to/disposable/detect.tflite and set TEST_LITERT_DIR to the absolute disposable directory before running Go tests. Never use the fixture as a detection model.
