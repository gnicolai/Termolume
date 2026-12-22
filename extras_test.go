package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProfileGallery(t *testing.T) {
	folder = t.TempDir()
	prefs = config{English: true, AutoLive: true}
	prefs.Presets[0] = &profile{[4]int{1, 1, 1, 1}, 50, 1}
	savePrefs()
	prefs = config{}
	loadPrefs()
	if !prefs.AutoLive || !prefs.English || !valid(prefs.Presets[0]) {
		t.Fatal()
	}
	prefs.Presets[0].Levels[0] = 6
	if valid(prefs.Presets[0]) {
		t.Fatal()
	}
	for _, n := range []string{"TE425S-a.mp4", "TE425S-b.png", "TE425S-report.txt", "other.png"} {
		os.WriteFile(filepath.Join(folder, n), nil, 0600)
	}
	if g := gallery(); len(g) != 2 || g[0] != "TE425S-b.png" {
		t.Fatal(g)
	}
}
func TestReadback(t *testing.T) {
	if st := parseInfo([]byte(`{"battery":1,"brightness":10}`)); st.Battery != "" || st.Labels[1] != "" {
		t.Fatal(st)
	}
	st := parseInfo([]byte(`{"data":{"battery_percent":79,"brightness":"4","seekzoom":20,"palette_id":9}}`))
	if st.Battery != "79%" || st.Labels[1] != "4" || st.Labels[3] != "2×" || st.Labels[0] != "Nero caldo" {
		t.Fatal(st)
	}
}
func TestFilter(t *testing.T) {
	f := &frame{8, 8, 24, make([]byte, 192), time.Now()}
	f.pix[27] = 12
	for i := range ramps {
		n := process(f, 1, i)
		if n == f || len(n.pix) != 192 {
			t.Fatal()
		}
	}
	if f.pix[27] != 12 || process(f, 1, -1).pix[27] >= 12 {
		t.Fatal()
	}
}
func TestReplay(t *testing.T) {
	engine = "ffmpeg"
	r := &ring{}
	r.reset(30)
	start := time.Now()
	for i := 0; i <= 31; i++ {
		r.add(&frame{64, 48, 192, make([]byte, 9216), start.Add(time.Duration(i) * time.Second)})
		for {
			r.mu.Lock()
			busy := r.busy
			r.mu.Unlock()
			if !busy {
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
	if r.seconds() != 30 {
		t.Fatal(r.seconds())
	}
	file := filepath.Join(t.TempDir(), "clip.mp4")
	if e := encodeList(r.list, file); e != nil {
		t.Fatal(e)
	}
	b, e := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=nb_frames", file).Output()
	if e != nil || !strings.Contains(string(b), "301") {
		t.Fatal(e, string(b))
	}
	r.reset(0)
	if r.seconds() != 0 || r.size != 0 {
		t.Fatal()
	}
}
