// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestTargets(t *testing.T) {
	for s, ok := range map[string]bool{"192.168.42.1": true, "10.0.1.2": true, "172.16.0.5": true, "172.32.0.1": false, "127.0.0.1": false, "192.168.1.256": false, "192.168.4.5:8554": false, "": false, "::1": false} {
		if (camera(s) != "") != ok {
			t.Fatal(s)
		}
	}
}
func TestNightPreview(t *testing.T) {
	raw := []byte{25, 45, 65, 255, 255, 255, 0, 0}
	f := &frame{2, 1, 8, bytes.Clone(raw), time.Now()}
	b := nightFrame(f)
	if !bytes.Equal(f.pix, raw) || b.pix[0] != 0 || b.pix[1] != 0 || b.pix[5] != 255 || b.pix[2] == 0 || nightFrame(f) != b {
		t.Fatal("preview")
	}
}
func TestMotionAndEvent(t *testing.T) {
	engine = "ffmpeg"
	folder = t.TempDir()
	events = motionState{active: true}
	clips.reset(15)
	defer stopEvents()
	t0 := time.Now()
	for i := 0; i <= 161; i++ {
		f := &frame{96, 72, 288, make([]byte, 96*72*3), t0.Add(time.Duration(i) * 100 * time.Millisecond)}
		if i >= 6 {
			for j := range f.pix {
				f.pix[j] = 80
			}
		}
		if i == 60 || i == 61 {
			for j := 0; j < 288*10; j++ {
				f.pix[j] = 255
			}
		}
		eventTick(f)
		if i < 62 && !events.until.IsZero() {
			t.Fatal("static/global triggered")
		}
		if i == 62 && events.until.IsZero() {
			t.Fatal("motion missed")
		}
		for {
			clips.mu.Lock()
			busy := clips.busy
			clips.mu.Unlock()
			if !busy {
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
	eventTick(&frame{96, 72, 288, make([]byte, 96*72*3), t0.Add(16200 * time.Millisecond)})
	workers.Wait()
	files := gallery()
	if len(files) != 1 {
		t.Fatal(files)
	}
	path := filepath.Join(folder, files[0])
	out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=nb_frames", "-of", "csv=p=0", path).Output()
	t.Log("frames", string(out))
	if err != nil || !bytes.HasPrefix(out, []byte("15")) {
		t.Fatal(err, string(out))
	}
}
