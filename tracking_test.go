// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTrackStable(t *testing.T) {
	defer func() { marks.Store(nil); wildlife = false; serial = 0 }()
	wildlife = true
	for _, en := range []bool{false, true} {
		for c := 0; c < 3; c++ {
			for _, ch := range strings.ToUpper(category(c, en)) {
				if ch != ' ' && glyph[ch] == [5]byte{} {
					t.Fatal(ch)
				}
			}
		}
	}
	now := time.Now()
	trackFrame(&inference{[]detection{{0, .94, .1, .2, .4, .7}}, now, 2}, false)
	id := marks.Load().tracks[0].id
	trackFrame(&inference{[]detection{{0, .88, .12, .2, .42, .7}, {0, .8, .2, .25, .5, .75}}, now.Add(50 * time.Millisecond), 2}, false)
	a := marks.Load().tracks
	if len(a) != 2 || a[0].id != id || a[1].id == id || !strings.Contains(a[0].text, "Animale") {
		t.Fatal(a)
	}
}
func TestRecordedOverlay(t *testing.T) {
	defer func() { marks.Store(nil); wildlife = false; serial = 0 }()
	engine = "ffmpeg"
	folder = t.TempDir()
	wildlife = true
	serial = 0
	f := &frame{640, 480, 1920, bytes.Repeat([]byte{43}, 640*480*3), time.Now()}
	trackFrame(&inference{[]detection{{0, .945, .09, .19, .38, .59}, {1, .82, .59, .22, .89, .83}, {2, .61, .27, .68, .46, .91}}, f.stamp, 3}, false)
	o := marks.Load()
	v := annotated(f, o)
	if bytes.Equal(f.pix, v.pix) || f.pix[0] != 43 || annotated(f, nil) != f {
		t.Fatal("paint")
	}
	if o.visible(&frame{stamp: f.stamp.Add(time.Second)}) {
		t.Fatal("stale")
	}
	png := filepath.Join(folder, "tracking.png")
	if e := snapshot(v, png); e != nil {
		t.Fatal(e)
	}
	if os.Getenv("TL_SAMPLE") != "" {
		snapshot(v, os.Getenv("TL_SAMPLE"))
	}
	s := &session{}
	s.last.Store(f)
	mp := filepath.Join(folder, "manual.mp4")
	rec := record(s, mp)
	var r ring
	r.reset(15)
	for i := 0; i < 4; i++ {
		g := *f
		g.stamp = f.stamp.Add(time.Duration(i) * 100 * time.Millisecond)
		r.add(&g)
		time.Sleep(100 * time.Millisecond)
	}
	close(rec.stop)
	<-rec.done
	r.mu.Lock()
	list := append([]sample(nil), r.list...)
	r.mu.Unlock()
	replay := filepath.Join(folder, "replay.mp4")
	if len(list) < 2 || encodeList(list, replay) != nil {
		t.Fatal("replay")
	}
	for _, path := range []string{png, mp, replay} {
		pixels, e := exec.Command("ffmpeg", "-v", "error", "-i", path, "-frames:v", "1", "-pix_fmt", "rgb24", "-threads", "1", "-f", "rawvideo", "pipe:1").Output()
		if e != nil || len(pixels) != 640*480*3 {
			t.Fatal(path, e)
		}
		n := 0
		for i := 0; i < len(pixels); i += 3 {
			if pixels[i+2] > 130 || pixels[i] > 130 {
				n++
			}
		}
		if n < 2300 {
			t.Fatal(path, n)
		}
		t.Log(filepath.Base(path), n, "bright pixels")
	}
}

func TestShortOcclusion(t *testing.T) {
	clearAI()
	defer func() { clearAI(); serial = 0; memory = nil }()
	now := time.Now()
	d := detection{0, .92, .1, .2, .4, .7}
	step := func(ms int, boxes ...detection) []track {
		trackFrame(&inference{boxes, now.Add(time.Duration(ms) * time.Millisecond), 0}, true)
		return marks.Load().tracks
	}
	id := step(0, d)[0].id
	d.L = .12
	if got := step(90, d)[0]; got.L <= .1 || got.L >= .12 || got.id != id {
		t.Fatal(got)
	}
	if len(step(180)) != 0 {
		t.Fatal("ghost box")
	}
	if got := step(520, d)[0]; got.id != id || got.L != d.L {
		t.Fatal(got)
	}
	step(720)
	if step(1250, d)[0].id == id {
		t.Fatal("expired id")
	}
}
