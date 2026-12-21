// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func hide(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func prepare() error {
	base, _ := os.UserCacheDir()
	if base != "" {
		p := filepath.Join(base, "OpenThermal", "0.4", "ffmpeg-3256173f3f8b.exe")
		if f, e := os.Open(p); e == nil {
			h := sha256.New()
			_, e = io.Copy(h, f)
			f.Close()
			if e == nil && fmt.Sprintf("%x", h.Sum(nil)) == "3256173f3f8bffd7df12227c68adf68025edb1832273a9530688a7bb1ed8edec" {
				engine = p
				return nil
			}
		}
	}
	p, e := exec.LookPath("ffmpeg.exe")
	if e == nil && filepath.IsAbs(p) {
		engine = p
		return nil
	}
	return fmt.Errorf("FFmpeg non trovato. Installa FFmpeg con libx264 e riapri Termolume.\nFFmpeg unavailable. Install FFmpeg with libx264 and reopen Termolume.\nhttps://ffmpeg.org/download.html")
}
