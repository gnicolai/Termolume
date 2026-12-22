// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func playFile(path string) *session {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) {
		return nil
	}
	if st, e := os.Stat(path); e != nil || !st.Mode().IsRegular() {
		return nil
	}
	args := []string{"-nostdin", "-v", "error", "-protocol_whitelist", "file", "-threads", "2", "-re"}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpeg", ".jpg":
		args = append(args, "-f", "image2", "-pattern_type", "none", "-loop", "1", "-framerate", "10")
	case ".mp4", ".mov", ".m4v":
		args = append(args, "-f", "mov", "-stream_loop", "-1")
	case ".avi":
		args = append(args, "-f", "avi", "-stream_loop", "-1")
	case ".mkv", ".webm":
		args = append(args, "-f", "matroska", "-stream_loop", "-1")
	default:
		return nil
	}
	args = append(args, "-i", path, "-map", "0:v:0", "-an", "-threads", "1", "-vf", "scale=w='min(iw,1280)':h='min(ih,1280)':force_original_aspect_ratio=decrease", "-pix_fmt", "bgr24", "-c:v", "bmp", "-f", "image2pipe", "pipe:1")
	ctx, cancel := context.WithCancel(context.Background())
	s := &session{cancel: cancel, local: true}
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer cancel()
		cmd := exec.CommandContext(ctx, engine, args...)
		hide(cmd)
		out, e := cmd.StdoutPipe()
		if e != nil || cmd.Start() != nil {
			s.ended.Store(true)
			return
		}
		timer := time.AfterFunc(15*time.Second, cancel)
		for ctx.Err() == nil {
			f, err := readBMP(out)
			if err != nil {
				break
			}
			timer.Reset(10 * time.Second)
			if ctx.Err() != nil {
				break
			}
			s.last.Store(f)
			history.add(f)
			s.count.Add(1)
		}
		timer.Stop()
		cancel()
		cmd.Wait()
		s.ended.Store(true)
	}()
	return s
}

// clipboardDIB handles standard Windows 24/32-bit BI_RGB clipboard data.
func clipboardDIB(data []byte) *frame {
	if len(data) < 40 {
		return nil
	}
	u := func(i int) int { return int(binary.LittleEndian.Uint32(data[i:])) }
	header, w, h := u(0), u(4), int(int32(u(8)))
	bits := u(12) >> 16
	if header < 40 || header > 124 || w < 1 || w > 4096 || h == 0 || h < -4096 || h > 4096 || u(12)&65535 != 1 || (bits != 24 && bits != 32) || u(16) != 0 || u(32) != 0 {
		return nil
	}
	up := h < 0
	if up {
		h = -h
	}
	src := (w*(bits/8) + 3) &^ 3
	if header+h*src > len(data) {
		return nil
	}
	stride := (w*3 + 3) &^ 3
	f := &frame{w, h, stride, make([]byte, h*stride), time.Now()}
	for y := 0; y < h; y++ {
		dst := y * stride
		if up {
			dst = (h - 1 - y) * stride
		}
		for x := 0; x < w; x++ {
			i := header + y*src + x*(bits/8)
			copy(f.pix[dst+x*3:dst+x*3+3], data[i:i+3])
		}
	}
	return f
}
func repeatImage(f *frame) *session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &session{local: true, cancel: cancel}
	workers.Add(1)
	go func() {
		defer workers.Done()
		tick := time.NewTicker(time.Second / 8)
		defer tick.Stop()
		for ctx.Err() == nil {
			g := *f
			g.stamp = time.Now()
			s.last.Store(&g)
			history.add(&g)
			s.count.Add(1)
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()
	return s
}
