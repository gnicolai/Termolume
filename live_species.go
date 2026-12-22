// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

type cropJob struct {
	id     int
	image  *frame
	box    detection
	invert bool
}
type guess struct {
	Name  string
	Score float64
	id    int
	when  time.Time
}
type classifier struct {
	cancel        context.CancelFunc
	ready, failed atomic.Bool
	jobs          chan cropJob
	results       chan guess
	cache         map[int]guess
	history       map[int][]guess
}

var liveNet *classifier
var speciesOptOut bool

func installed(dir string) bool {
	for _, n := range []string{"model.onnx", "labelmap.txt", "species.py"} {
		if _, e := os.Stat(filepath.Join(dir, n)); e != nil {
			return false
		}
	}
	return true
}
func stopSpecies() {
	if liveNet != nil {
		liveNet.cancel()
		liveNet = nil
	}
}
func startSpeciesLive(py, dir string) {
	stopSpecies()
	ctx, cancel := context.WithCancel(context.Background())
	c := &classifier{cancel: cancel, jobs: make(chan cropJob), results: make(chan guess, 1), cache: map[int]guess{}}
	liveNet = c
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer cancel()
		defer c.failed.Store(true)
		cmd := exec.CommandContext(ctx, py, "-I", "-u", filepath.Join(dir, "species.py"), "--live")
		hide(cmd)
		if log, e := os.Create(filepath.Join(folder, "Species-live.log")); e == nil {
			defer log.Close()
			cmd.Stderr = log
		}
		in, e := cmd.StdinPipe()
		if e != nil {
			return
		}
		out, e := cmd.StdoutPipe()
		if e != nil {
			return
		}
		if cmd.Start() != nil {
			return
		}
		defer func() { in.Close(); cmd.Process.Kill(); cmd.Wait() }()
		timeout := time.AfterFunc(time.Minute, cancel)
		defer timeout.Stop()
		scan := bufio.NewScanner(out)
		if !scan.Scan() || scan.Text() != "READY" {
			return
		}
		timeout.Stop()
		c.ready.Store(true)
		for {
			var j cropJob
			select {
			case <-ctx.Done():
				return
			case j = <-c.jobs:
			}
			data := packCrop(j)
			j.image = nil
			timeout.Reset(30 * time.Second)
			if _, err := in.Write(data); err != nil || !scan.Scan() {
				return
			}
			timeout.Stop()
			var g guess
			if json.Unmarshal(scan.Bytes(), &g) != nil {
				return
			}
			g.id = j.id
			g.when = time.Now()
			select {
			case c.results <- g:
			case <-ctx.Done():
				return
			}
		}
	}()
}
func packCrop(j cropJob) []byte {
	f, b := j.image, j.box
	l, r := int(b.L*float64(f.w)+.5), int(b.R*float64(f.w)+.5)
	t, d := int(b.T*float64(f.h)+.5), int(b.B*float64(f.h)+.5)
	w, h := r-l, d-t
	data := make([]byte, 8+w*h*3)
	binary.LittleEndian.PutUint32(data, uint32(w))
	binary.LittleEndian.PutUint32(data[4:], uint32(h))
	for y := 0; y < h; y++ {
		p := (f.h-d+y)*f.stride + l*3
		copy(data[8+y*w*3:], f.pix[p:p+w*3])
	}
	if j.invert {
		for i := 8; i < len(data); i++ {
			data[i] = 255 - data[i]
		}
	}
	return data
}

var speciesIT = map[string]string{
	"red deer": "Cervo nobile", "american badger": "Tasso americano", "eurasian badger": "Tasso europeo", "greater hog badger": "Tasso naso di porco", "european roe deer": "Capriolo", "white-tailed deer": "Cervo coda bianca", "mule deer": "Cervo mulo", "common fallow deer": "Daino", "european rabbit": "Coniglio europeo", "european hare": "Lepre europea", "eastern cottontail": "Silvilago", "wild boar": "Cinghiale", "red fox": "Volpe rossa", "grey wolf": "Lupo", "gray wolf": "Lupo", "domestic dog": "Cane", "domestic cat": "Gatto", "cervidae family": "Cervide", "rabbit and hare family": "Leporidae", "common barn owl": "Barbagianni", "giraffe": "Giraffa", "mountain hare": "Lepre alpina", "sika deer": "Cervo sika", "reindeer": "Renna",
}

func (g guess) label(en bool) string {
	name := g.Name
	if g.Score < .35 || g.Score > 1 || name == "" || name == "blank" || name == "unknown" || name == "human" || name == "vehicle" || name == "animal" {
		return ""
	}
	if !en && speciesIT[name] != "" {
		name = speciesIT[name]
	}
	name = strings.Map(func(r rune) rune {
		if r == '-' || r == '/' {
			return ' '
		}
		if r == ' ' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, name)
	if len(name) > 27 || name == "" {
		return ""
	}
	return fmt.Sprintf("%s? %.0f%%", name, g.Score*100)
}
func updateSpecies(f *frame, invert, en bool) {
	c, o := liveNet, marks.Load()
	if c == nil || !c.ready.Load() || c.failed.Load() || o == nil {
		return
	}
	now := time.Now()
	select {
	case g := <-c.results:
		c.consider(g)
	default:
	}
	for id, g := range c.cache {
		if now.Sub(g.when) > 5*time.Second {
			delete(c.cache, id)
			delete(c.history, id)
		}
	}
	var job cropJob
	var oldest time.Time
	var copyOverlay *overlay
	for i, t := range o.tracks {
		if t.C != 0 {
			continue
		}
		g := c.cache[t.id]
		txt := fmt.Sprintf("%s #%d %.0f%%", map[bool]string{true: "Animal", false: "Animale"}[en], t.id, t.S*100)
		if s := g.label(en); s != "" {
			txt = s + "\n" + fmt.Sprintf("#%d  MD %.0f%%", t.id, t.S*100)
		}
		if txt != t.text {
			if copyOverlay == nil {
				copyOverlay = &overlay{o.stamp, append([]track(nil), o.tracks...)}
			}
			copyOverlay.tracks[i].text = txt
		}
		if f == nil || !f.stamp.Equal(o.stamp) || now.Sub(g.when) < 750*time.Millisecond || job.id != 0 && !g.when.Before(oldest) {
			continue
		}
		b := t.detection
		if (b.R-b.L)*float64(f.w) < 12 || (b.B-b.T)*float64(f.h) < 12 {
			continue
		}
		job = cropJob{t.id, f, b, invert}
		oldest = g.when
	}
	if copyOverlay != nil {
		marks.Store(copyOverlay)
	}
	if job.id != 0 {
		select {
		case c.jobs <- job:
		default:
		}
	}
}
