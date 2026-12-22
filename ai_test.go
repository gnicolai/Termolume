// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAIGate(t *testing.T) {
	clearAI()
	defer clearAI()
	now := time.Now()
	for i, c := range []int{1, 2, 2, 2, 3, 3} {
		stamp := now.Add(time.Duration(i) * 200 * time.Millisecond)
		b := detection{c, .8, .2, .3, .4, .5}
		r := &inference{[]detection{b, b}, stamp, 100}
		if chooseAI(r, stamp) != (i == 2 || i == 5) || chooseAI(r, stamp) {
			t.Fatal(i)
		}
	}
	if chooseAI(&inference{[]detection{{1, .9, .1, .1, .2, .3}}, now, 2}, now.Add(2*time.Second)) {
		t.Fatal("expired")
	}
	for _, b := range []detection{{-1, .8, 0, 0, 1, 1}, {4, .8, 0, 0, 1, 1}, {1, .44, 0, 0, 1, 1}, {1, .9, 1, 0, 0, 1}} {
		if b.usable() {
			t.Fatal(b)
		}
	}
}
func TestAIWorker(t *testing.T) {
	dir := os.Getenv("TEST_LITERT_DIR")
	if dir == "" {
		t.Skip("requires temporary LiteRT fixture")
	}
	folder = t.TempDir()
	s := &session{}
	d := beginAI(s, filepath.Join(dir, "venv/bin/python"), filepath.Join(dir, "detect.py"), false)
	defer func() { d.cancel(); workers.Wait() }()
	for until := time.Now().Add(10 * time.Second); time.Now().Before(until); {
		s.last.Store(&frame{322, 240, 968, make([]byte, 968*240), time.Now()})
		if d.failed.Load() {
			log, _ := os.ReadFile(filepath.Join(folder, "AI.log"))
			t.Fatal(string(log))
		}
		if r := d.last.Load(); r != nil {
			if len(r.boxes) != 2 || r.boxes[0].C != 3 || r.boxes[1].C != 2 || r.boxes[0].L < .299 || r.boxes[0].L > .301 {
				t.Fatal(r)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("No response")
}
func TestClipsOnAIOnly(t *testing.T) {
	clearAI()
	aiClips = true
	events = motionState{active: true}
	clips.reset(15)
	folder = t.TempDir()
	engine = "ffmpeg"
	defer func() { stopAI(); workers.Wait() }()
	now := time.Now()
	for i := 0; i < 5; i++ {
		stamp := now.Add(time.Duration(i) * 200 * time.Millisecond)
		f := &frame{96, 72, 288, make([]byte, 96*72*3), stamp}
		if i%2 == 1 {
			for j := 0; j < 288*20; j++ {
				f.pix[j] = 255
			}
		}
		r := &inference{stamp: stamp}
		if i >= 3 {
			r.boxes = []detection{{3, .8, .1, .1, .9, .9}}
		}
		triggered = chooseAI(r, stamp)
		eventTick(f)
		if events.until.IsZero() != (i < 4) {
			t.Fatal(i)
		}
	}
	if events.until.Sub(now) != 10800*time.Millisecond {
		t.Fatal("duration")
	}
}
