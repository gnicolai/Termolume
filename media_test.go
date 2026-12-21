package main

import (
	"bytes"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMedia(t *testing.T) {
	engine = "ffmpeg"
	folder = t.TempDir()
	bmp, e := exec.Command(engine, "-v", "error", "-f", "lavfi", "-i", "testsrc=size=322x240", "-frames:v", "1", "-pix_fmt", "bgr24", "-threads", "1", "-c:v", "bmp", "-f", "image2pipe", "pipe:1").Output()
	if e != nil {
		t.Fatal(e)
	}
	f, e := readBMP(bytes.NewReader(bmp))
	if e != nil || f.w != 322 || f.h != 240 {
		t.Fatal(e)
	}
	path := filepath.Join(folder, "shot.png")
	if e = snapshot(f, path); e != nil {
		t.Fatal(e)
	}
	file, _ := os.Open(path)
	img, e := png.Decode(file)
	file.Close()
	if e != nil || img.Bounds().Dx() != 322 {
		t.Fatal(e)
	}
	s := &session{}
	f.stamp = time.Now()
	s.last.Store(f)
	video := filepath.Join(folder, "video.mp4")
	r := record(s, video)
	time.Sleep(1200 * time.Millisecond)
	close(r.stop)
	<-r.done
	b, e := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height", video).Output()
	if e != nil || !strings.Contains(string(b), "h264") || !strings.Contains(string(b), "width=322") {
		t.Fatal(e, string(b))
	}
	t.Log(string(b))
	if e = exec.Command("ffmpeg", "-v", "error", "-i", video, "-f", "null", "-").Run(); e != nil {
		t.Fatal(e)
	}
}
func TestInvalid(t *testing.T) {
	if _, e := readBMP(strings.NewReader(strings.Repeat("x", 100))); e == nil {
		t.Fatal()
	}
	if _, e := request(4, 0); e == nil {
		t.Fatal()
	}
}
func TestControls(t *testing.T) {
	for i, c := range controls {
		for j := range c.values {
			r, e := request(i, j)
			if e != nil || r.Host != "192.168.42.1" {
				t.Fatal(e)
			}
			b, _ := io.ReadAll(r.Body)
			if i < 3 {
				var x byte
				for _, a := range b[2:11] {
					x ^= a
				}
				if len(b) != 12 || x != 0 || b[11] != 240 {
					t.Fatal()
				}
			} else if r.Method != "PUT" {
				t.Fatal()
			}
		}
	}
}
