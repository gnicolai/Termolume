# Termolume 0.13 beta • English guide

Created by Giulio Nicolai.

## Using 0.13

1. Close Termolume, back up your installation and merge the new folder into it. Replace matching files including Termolume.exe, ai/ground.py and ai/species.py. Keep existing Python environments and models.
2. On first setup install Python 3.12 x64 and run Setup-Ground.cmd online. For optional species suggestions run Setup-Species.cmd (about 224 MB for the model). Reuse working installations from 0.12.
3. Open a file or connect to a camera. With AI stopped choose AI → MegaDetector → Adaptive and start AI. It starts at 640, checks at 640 every fourth analysis and uses 320 between checks. After small, weak or fewer animal detections at 320 the next two analyses use 640. Track IDs continue across changes. Fast and Quality use fixed sizes.
4. Click Region to cycle through World (default), Europe and North America. This setting stays on the PC. No GPS. The live filter accepts a species listed in at least one included territory. Regional coverage is approximate. Rare or introduced animals may be missed. Excluded guesses revert to Animal. Use World for unrestricted tests.
5. Species starts automatically when installed. The upper line shows the suggested name with a question mark and the mean of agreeing scores. The lower line shows ID and MegaDetector score. Two of the last three classifications of the same track within five seconds must agree at 35% or higher. Crops must be at least 12 pixels per side. Local jobs run one at a time with a minimum 750 ms pause per ID. High scores can still be wrong.
6. Captures include available labels. Dataset annotations remain manual. Press C and select a box to run the SpeciesNet report on two crops without regional or temporal filtering. For ERR check Species-live.log in the reports directory.

## Speed and tracking

- Open AI, choose MegaDetector and select Fast 320 or Quality 640 while AI is stopped. Start AI. Quality is the default. Fast may miss distant animals. Test MDV6 always checks both sizes with BASE at 640.
- Boxes with substantial overlap are smoothed. An ID can be recovered for up to 650 ms if the same class returns in the same area. Missed detections have no predicted boxes. Nearby subjects may swap IDs.

## MegaDetector V6 Compact

Extract the whole folder. Run Setup-Ground.cmd online with Python 3.12 x64 and wait for AI OK. For an in-place update close Termolume, back up the previous version and merge all files, keeping existing ai environments. Replace files with matching names.
Open AI, select MegaDetector while stopped and start AI. It detects generic animals, people and vehicles. Quality uses 640 px. Diagnostics also run at 320 px and compare against BAMBI on the same frame if ai/bambi.pt exists. Setup-Fauna.cmd is only for that optional non-commercial comparison.

1. Load a thermal frame without player controls. Press C and draw a tight box around the whole animal. Click Test MDV6.
2. The report opens in Notepad and is saved in %USERPROFILE%\Termolume. Minimize Notepad and click ‹ and › to compare runs. White marks the reference. Blue boxes have centers inside the selection and gold boxes have centers outside. Without a selection all centers count as inside and CROP is skipped.
3. White uses the original and Black inverts it. BASE uses the detector at 640 and 25%. Other runs use 1%. TEST varies resolution, PAD halves the scene on gray and CROP uses the selection with up to 30% extra on each side.
4. The center count and the intersection over union count at 0.25 are separate. Each species shows its best inside score (IN) or its best outside score (OUT) if none are inside. Inspect each box visually. Scores are uncalibrated.

Close test returns to review. This local test leaves live settings unchanged, saves no frame and adds no proposals to the dataset. CPU usage can increase. See MDV6-error.log for errors.

## Review detections

Press **C** on live video, a photo or local playback, or use **AI → Review detections**. Exit palette comparison first. The preview freezes while the input and recordings continue. AI is optional.

1. Click a box or use the panel arrows to select it. Correct the class and choose the viewing angle.
2. Drag diagonally to add a missing box. Replace each question mark with a class. To change the bounds delete the box and redraw it.
3. Delete removes false detections. Ctrl+Z undoes the last edit. Esc discards the review.
4. Check every subject including filtered classes. Save ZIP creates one local sample. Confirm an empty sample only when none of the listed classes is present.

Find samples in %USERPROFILE%\Termolume\Dataset. Each archive contains a PNG without Termolume overlays, normalized YOLO annotations, classes.txt with zero-based IDs and JSON with visible predictions and reviewed labels. Original camera overlays remain. Extra labels do not change the installed model. Nothing is uploaded automatically. Review privacy and redistribution rights before sharing.

## Test without a camera



Use Win + Shift + S on a thermal video, then press Ctrl + V in Termolume. Try [Roe deer at 30 m with ZEISS DTI 3/35](https://www.youtube.com/watch?v=vov2gOcyp6I). The species is reported by the uploader. Keep the whole thermal scene. Open file or Ctrl + O also accepts PNG/JPG and MP4/MOV/M4V/AVI/MKV/WebM. Files loop without sound at up to 1280 pixels on the longest side. In FILE mode camera controls are disabled. Choose MegaDetector, match the input polarity and start AI after each source change. Close file stops playback.

Start at 45% with all species enabled. Test independent side views, empty scenes and video for tracking. Repeating one still does not establish accuracy. Aerial training may limit ground-level performance.

## First launch

1. On Windows 10 or 11 x64, open PowerShell and run `winget install --id Gyan.FFmpeg -e`. Alternatively, install a [Windows build of FFmpeg](https://ffmpeg.org/download.html) with libx264 and add the folder containing ffmpeg.exe to your PATH.
2. Reopen PowerShell and run `ffmpeg -version`. If you see the version number, extract the Termolume ZIP.
3. Close other camera viewers. Enable Wi-Fi on the monocular and connect the PC to its hotspot, even if Windows reports no Internet access.
4. Open Termolume.exe, select **EN** and click **Connect**. Press F11 to toggle fullscreen.

This beta is unsigned. Use only your own device hotspot. RTSP and HTTP are unencrypted. Video is silent.

## Wildlife and tracking

Run Setup-AI.cmd for Standard. MegaDetector only needs Setup-Ground.cmd. Start with White hot and 45%. Stop AI before switching profiles.

Live boxes, class names, temporary IDs and scores are burned into PNGs, manual video, event clips and replay while detection is active. Stop AI for clean captures. The number after # matches overlapping boxes of the same class in consecutive analyses. Occlusion, fast movement and crossings may interrupt or swap IDs. IDs do not establish persistent identity.

BAMBI is available only as a diagnostic reference. See NOTICE.md for sources and licenses.

## Local AI detection · experimental

1. Extract the complete folder to a writable location. Keep Termolume.exe beside Setup-AI.cmd and the ai folder. FFmpeg is still required for video.
2. While online run Setup-AI.cmd. If needed, install Python 3.12 x64 with `winget install --id Python.Python.3.12 -e --architecture x64` and rerun setup. It installs dependencies into ai/venv, downloads the NoxVision model and runs inference on a blank frame. Wait for **AI OK**. Recreate the environment after moving the folder. Skip setup for video only.
3. Connect to the camera and start live view in White hot. Open **AI → Start AI**. A opens the panel outside fullscreen. Start at 45% and increase the threshold to reduce false alarms. Scores are uncalibrated. You can filter cars, cats, dogs and people. For Black hot select the corresponding input to invert locally. This leaves the device unchanged. Color palettes may degrade detection.
4. **AI event clips** replaces motion triggering. Two consecutive samples with the same class start a clip, even if they represent different objects. That class must disappear and return to trigger again. Clips end in -ai.mp4.

Standard CPU inference runs locally using two threads at up to about 5.5 samples per second. Processing time excludes video latency. Results older than one second are ignored. Comparison hides boxes. Disconnect stops AI. Check the setup output or %USERPROFILE%\\Termolume\\AI.log on error. Move an incomplete detect.tflite out of the ai folder before retrying setup. The model is downloaded separately. Frames stay on the PC. The integration was tested with a fixed-output graph. Accuracy on a TE425S is unverified. Do not rely on detection for safety decisions.

## Options and notification area

- Minimize to keep Termolume running in the Windows notification area. Click the logo to restore the window or right-click for the menu. Closing the window exits. Recording continues while minimized.
- **N** toggles the red preview and interface. Saved footage retains the original colors.
- **Automatic clips**. Keep the camera still and enable this option during live view. Repeated local brightness changes trigger recording. Camera motion, palette changes or calibration may cause false positives. No object classification. Clips can include up to 5 seconds before motion and about 10 after, at 10 fps, silent, up to 640 pixels wide. Cooldown is 5 seconds. Check free disk space. Disconnect disables the feature.
- **IP**. Disconnect, click the address, type a private IPv4 address and press Enter. Esc cancels. Port 8554 and /video are fixed. Guide controls are available only at 192.168.42.1. Changing the IP clears the associated Termolume profile.

## Automatic startup

1. During live view choose **Options → Remember current network**. Check the name. Termolume stores the profile name and adapter ID in profiles.json without passwords. Reading the profile may require Windows location access.
2. Enable Auto and reopen Termolume. When the saved adapter is disconnected the app requests a connection using its saved Windows profile every 10 seconds. If connected elsewhere, select the camera network manually. After a full power cycle enable Wi-Fi on the TE425S manually.
3. Without a saved profile Auto checks the local address range 192.168.42.2–254 for the TE425S. Other networks using that range may trigger a connection attempt. Custom addresses without a profile are tried directly. Disconnect stops retries. If necessary turn Auto off and connect manually.

## Device
50 ms adds a local queue after decoding, capped at 12 frames. Try 0 for minimum added delay or 100 and 250 for uneven playback. The app displays decoded fps. Max Δ is the largest observed gap between sampled frames, affected by PC load. Retries count additional connection attempts.
Read device requests battery and current settings manually. Values expire in 60 seconds. Missing fields are shown as n/a. Selected values are local. Enable controls, adjust with + and − and press Send for each change. Check the eyepiece and refresh after sending. HTTP 200 alone does not confirm a change. Save the original values first. Amber is unverified and omitted.

## Studio
Enable replay before an event. Choose 30, 60 or 120 seconds. Save replay writes available frames as silent H.264 MP4 at 10 fps up to 640 pixels wide. The 96 MiB memory limit can shorten the window. Changing duration, disconnecting or restarting the stream clears memory.
Compare freezes the preview for six illustrative local maps of visible luminance. Start with white hot if possible. No temperatures are recovered. Esc or Close comparison returns to live view. Denoising affects preview only. Captures and recordings still use incoming frames during comparison.
Select slot 01, 02 or 03 and Save to replace it with the proposed controls, buffer and denoising. Load restores local choices. Send each desired setting separately.

## Gallery and support
Snapshot saves a PNG at received resolution. Recording produces silent 25 fps H.264 MP4 with possible skipped or repeated frames. Stop finalizes it. On signal loss recording stops, video reconnects and recording must be restarted manually. Refresh the file list and select a file to open the associated Windows app. Open folder for %USERPROFILE%\Termolume including profiles.json and reports.
If playback fails, check FFmpeg, power and Wi-Fi. Disconnect before testing rtsp://192.168.42.1:8554/video in VLC. Save a report, review the text and [file an issue](https://github.com/gnicolai/Termolume/issues/new/choose). Include Windows version, model, firmware and steps. Remove credentials, serials and private media. No automatic uploads.
