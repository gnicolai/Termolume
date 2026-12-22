package main

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalPlayback(t *testing.T) {
	engine = "ffmpeg"
	folder = t.TempDir()
	for _, ext := range []string{"png", "jpg", "mp4"} {
		path := filepath.Join(folder, "demo 100%."+ext)
		count := "1"
		if ext == "mp4" {
			count = "3"
		}
		if o, e := exec.Command(engine, "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=320x240:rate=10", "-frames:v", count, "-threads", "1", path).CombinedOutput(); e != nil {
			t.Fatal(e, string(o))
		}
		s := playFile(path)
		if s == nil || !s.local {
			t.Fatal(ext)
		}
		for until := time.Now().Add(4 * time.Second); time.Now().Before(until) && s.count.Load() < 7 && !s.ended.Load(); {
			time.Sleep(50 * time.Millisecond)
		}
		s.cancel()
		workers.Wait()
		if s.count.Load() < 7 || s.last.Load().w != 320 {
			t.Fatal(ext, s.count.Load())
		}
	}
	if playFile("https://example.com/demo.mp4") != nil {
		t.Fatal("remote")
	}
}
func TestClipboard(t *testing.T) {
	data := make([]byte, 48)
	data[0] = 40
	data[4] = 1
	data[8] = 2
	data[12] = 1
	data[14] = 32
	data[40] = 17
	data[44] = 93
	f := clipboardDIB(data)
	if f == nil || f.pix[0] != 17 || f.pix[4] != 93 {
		t.Fatal("BGR")
	}
	if clipboardDIB(data[:47]) != nil {
		t.Fatal("invalid")
	}
	data[8] = 254
	data[9] = 255
	data[10] = 255
	data[11] = 255
	if clipboardDIB(data).pix[0] != 93 {
		t.Fatal("orientation")
	}
	s := repeatImage(f)
	time.Sleep(300 * time.Millisecond)
	s.cancel()
	workers.Wait()
	if s.count.Load() < 2 {
		t.Fatal("repeat")
	}
}
