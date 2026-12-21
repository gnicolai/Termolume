# Termolume 0.5 alpha • English guide

Created by Giulio Nicolai.

## First launch

1. On Windows 10 or 11 x64, open PowerShell and run `winget install --id Gyan.FFmpeg -e`. Alternatively, install a [Windows build of FFmpeg](https://ffmpeg.org/download.html) with libx264 and add the folder containing ffmpeg.exe to your PATH.
2. Reopen PowerShell and run `ffmpeg -version`. If you see the version number, extract the Termolume ZIP.
3. Close other camera viewers. Enable Wi-Fi on the monocular and connect the PC to its hotspot, even if Windows reports no Internet access.
4. Open Termolume.exe, select **EN** and click **Connect**. Press F11 to toggle fullscreen.

This alpha is unsigned. Use only your own device hotspot. RTSP and HTTP are unencrypted. Video is silent.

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
