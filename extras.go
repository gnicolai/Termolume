// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type profile struct {
	Levels       [4]int
	Delay, Noise int
}
type config struct {
	Region   int
	Night    bool
	Camera   string
	Wifi     wifiProfile
	English  bool
	AutoLive bool
	Presets  [3]*profile
}

var prefs config

func valid(p *profile) bool {
	if p == nil || p.Noise < 0 || p.Noise > 2 {
		return false
	}
	for i, v := range p.Levels {
		if v < 0 || v >= len(controls[i].values) {
			return false
		}
	}
	return p.Delay == 0 || p.Delay == 50 || p.Delay == 100 || p.Delay == 250
}
func configPath() string { return filepath.Join(folder, "profiles.json") }
func savePrefs() {
	b, _ := json.MarshalIndent(prefs, "", "  ")
	if os.WriteFile(configPath(), b, 0600) != nil {
		note("Errore profilo")
	}
}
func loadPrefs() {
	if b, e := os.ReadFile(configPath()); e == nil {
		var p config
		if json.Unmarshal(b, &p) == nil {
			if p.Region < 0 || p.Region > 2 {
				p.Region = 0
			}
			prefs = p
		}
	}
}

type state struct {
	Battery string
	Labels  [4]string
	When    time.Time
}

func parseInfo(b []byte) state {
	var m map[string]any
	json.Unmarshal(b, &m)
	if sub, ok := m["data"].(map[string]any); ok {
		m = sub
	}
	var st state
	for _, k := range []string{"battery_percent", "battery_percentage", "batteryPercent", "battery_level_percent", "battery"} {
		v := fmt.Sprint(m[k])
		if k == "battery" && !strings.HasSuffix(v, "%") {
			continue
		}
		if n, e := strconv.Atoi(strings.TrimSuffix(v, "%")); e == nil && n >= 0 && n <= 100 {
			st.Battery = fmt.Sprint(n, "%")
			break
		}
	}
	for i, key := range []string{"palette_id", "brightness", "contrast", "seekzoom"} {
		v, e := strconv.Atoi(fmt.Sprint(m[key]))
		if e == nil {
			for j, id := range controls[i].values {
				if int(id) == v {
					st.Labels[i] = controls[i].labels[j]
				}
			}
		}
	}
	st.When = time.Now()
	return st
}

type update struct {
	origin *session
	status state
}

var reports = make(chan update, 4)
var reading atomic.Bool

func refresh(s *session) {
	if s == nil || !reading.CompareAndSwap(false, true) {
		return
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer reading.Store(false)
		c := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		st := state{When: time.Now()}
		for _, route := range []string{"measure/getDeviceInfo", "misc/deviceinfo"} {
			r, e := c.Get("http://192.168.42.1/api/v1/" + route)
			if e != nil {
				continue
			}
			b, e := io.ReadAll(io.LimitReader(r.Body, 32768))
			r.Body.Close()
			if e != nil || r.StatusCode != 200 {
				continue
			}
			v := parseInfo(b)
			if v.Battery != "" {
				st.Battery = v.Battery
			}
			for j, l := range v.Labels {
				if l != "" {
					st.Labels[j] = l
				}
			}
		}
		select {
		case reports <- update{s, st}:
		default:
		}
	}()
}
func mini(f *frame, max int) *image.RGBA {
	w := min(max, f.w)
	h := maxInt(1, f.h*w/f.w)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (f.h-1-y*f.h/h)*f.stride + x*f.w/w*3
			j := (y*w + x) * 4
			img.Pix[j] = f.pix[i+2]
			img.Pix[j+1] = f.pix[i+1]
			img.Pix[j+2] = f.pix[i]
			img.Pix[j+3] = 255
		}
	}
	return img
}
func maxInt(a, b int) int { return max(a, b) }

type sample struct {
	at   time.Time
	data []byte
}
type ring struct {
	mu         sync.Mutex
	list       []sample
	size       int
	duration   int
	busy       bool
	generation int
	last       time.Time
}

var history ring

func (r *ring) reset(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.list = nil
	r.duration = n
	r.size = 0
	r.generation++
	r.last = time.Time{}
}
func (r *ring) add(f *frame) {
	r.mu.Lock()
	if r.duration == 0 || r.busy || f.stamp.Sub(r.last) < 98*time.Millisecond {
		r.mu.Unlock()
		return
	}
	gen := r.generation
	r.last = f.stamp
	r.busy = true
	r.mu.Unlock()
	overlay := marks.Load()
	go func() {
		f = annotated(f, overlay)
		var b bytes.Buffer
		e := jpeg.Encode(&b, mini(f, 640), &jpeg.Options{Quality: 86})
		r.mu.Lock()
		defer r.mu.Unlock()
		r.busy = false
		if r.generation != gen || e != nil {
			return
		}
		r.list = append(r.list, sample{f.stamp, b.Bytes()})
		r.size += b.Len()
		for len(r.list) > 0 && (f.stamp.Sub(r.list[0].at) > time.Duration(r.duration)*time.Second || r.size > 96<<20) {
			r.size -= len(r.list[0].data)
			r.list[0] = sample{}
			r.list = r.list[1:]
		}
	}()
}
func (r *ring) seconds() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.list) < 2 {
		return 0
	}
	return int(r.list[len(r.list)-1].at.Sub(r.list[0].at).Seconds() + 0.1)
}

var exporting atomic.Bool

func exportHistory() {
	history.mu.Lock()
	list := append([]sample{}, history.list...)
	history.mu.Unlock()
	if len(list) < 2 || !exporting.CompareAndSwap(false, true) {
		return
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer exporting.Store(false)
		if encodeList(list, filename("-replay.mp4")) != nil {
			note("Errore replay")
		} else {
			note("Replay salvato")
		}
	}()
}
func encodeList(list []sample, path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, engine, "-nostdin", "-v", "error", "-n", "-f", "mjpeg", "-framerate", "10", "-i", "pipe:0", "-vf", "pad=ceil(iw/2)*2:ceil(ih/2)*2", "-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p", "-movflags", "+faststart", path)
	hide(cmd)
	w, e := cmd.StdinPipe()
	if e != nil {
		return e
	}
	if e = cmd.Start(); e != nil {
		return e
	}
	j := 0
	for t := list[0].at; !t.After(list[len(list)-1].at); t = t.Add(100 * time.Millisecond) {
		for j+1 < len(list) && !list[j+1].at.After(t) {
			j++
		}
		if _, e = w.Write(list[j].data); e != nil {
			break
		}
	}
	w.Close()
	end := cmd.Wait()
	if e != nil {
		return e
	}
	return end
}
func gallery() []string {
	d, _ := os.ReadDir(folder)
	names := []string{}
	for _, p := range d {
		n := p.Name()
		if p.Type().IsRegular() && strings.HasPrefix(n, "TE425S-") && (strings.HasSuffix(n, ".mp4") || strings.HasSuffix(n, ".png")) {
			names = append(names, n)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	return names
}

var ramps = [][]int{{0, 0xffffff}, {0xffffff, 0}, {0, 0xdddddd, 0xff281c}, {0x06011c, 0x72227a, 0xe54432, 0xffac20, 0xfffee6}, {0x06183b, 0x126dc2, 0x64daf8, 0xfeda50, 0xe33116}, {0x011510, 0x0b7a3a, 0x6fff70, 0xf3ffbf}}

func tone(p, n int) int {
	a := ramps[p]
	v := n * (len(a) - 1)
	i, t := v/255, v%255
	if i >= len(a)-1 {
		return a[len(a)-1]
	}
	rgb := 0
	for j := 0; j < 24; j += 8 {
		rgb |= (((a[i]>>j&255)*(255-t) + (a[i+1]>>j&255)*t) / 255) << j
	}
	return rgb
}
func process(f *frame, denoise, p int) *frame {
	if f == nil || denoise == 0 && p < 0 {
		return f
	}
	out := *f
	out.pix = append([]byte(nil), f.pix...)
	for y := 0; y < f.h; y++ {
		for x := 0; x < f.w; x++ {
			i := y*f.stride + 3*x
			if denoise > 0 && x > 0 && x < f.w-1 && y > 0 && y < f.h-1 {
				for j := i; j < i+3; j++ {
					sum, count := int(f.pix[j])*2, 2
					for _, d := range []int{-3, 3, -f.stride, f.stride} {
						diff := int(f.pix[j+d]) - int(f.pix[j])
						if diff < denoise*18 && diff > -denoise*18 {
							sum += int(f.pix[j+d])
							count++
						}
					}
					out.pix[j] = byte(sum / count)
				}
			}
			if p >= 0 {
				n := (int(out.pix[i])*29 + int(out.pix[i+1])*150 + int(out.pix[i+2])*77) >> 8
				c := tone(p, n)
				out.pix[i] = byte(c)
				out.pix[i+1] = byte(c >> 8)
				out.pix[i+2] = byte(c >> 16)
			}
		}
	}
	return &out
}
