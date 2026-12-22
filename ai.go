// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"
)

type detection struct {
	C             int
	S, L, T, R, B float64
}
type inference struct {
	boxes []detection
	stamp time.Time
	ms    int
}
type detector struct {
	source                atomic.Pointer[frame]
	cancel                context.CancelFunc
	last                  atomic.Pointer[inference]
	ready, failed, invert atomic.Bool
}

var model *detector
var wildlifeFast, adaptive bool
var threshold = 45
var enabled = [4]bool{true, true, true, true}
var triggered bool
var lastAI time.Time
var streak [4]int

func (d detection) usable() bool {
	return d.C >= 0 && d.C < len(enabled) && enabled[d.C] && d.S*100+0.00001 >= float64(threshold) && d.S <= 1 && d.L >= 0 && d.T >= 0 && d.L < d.R && d.T < d.B && d.R <= 1 && d.B <= 1
}
func chooseAI(r *inference, now time.Time) bool {
	if r == nil || now.Sub(r.stamp) > time.Second {
		streak = [4]int{}
		return false
	}
	if !lastAI.Before(r.stamp) {
		return false
	}
	if r.stamp.Sub(lastAI) > time.Second {
		streak = [4]int{}
	}
	lastAI = r.stamp
	var hit [4]bool
	for _, b := range r.boxes {
		if b.usable() {
			hit[b.C] = true
		}
	}
	ok := false
	for i, v := range hit {
		if v {
			streak[i]++
			if streak[i] == 2 {
				ok = true
			}
		} else {
			streak[i] = 0
		}
	}
	return ok
}
func clearAI() { marks.Store(nil); streak = [4]int{}; lastAI = time.Time{}; triggered = false }
func stopAI() {
	stopSpecies()
	if model != nil {
		model.cancel()
		model = nil
	}
	if aiClips {
		stopEvents()
		aiClips = false
	}
	clearAI()
}
func beginAI(s *session, python, script string, inverse bool) *detector {
	auto := adaptive && filepath.Base(script) == "ground.py"
	fast := wildlifeFast && filepath.Base(script) == "ground.py"
	ctx, cancel := context.WithCancel(context.Background())
	d := &detector{cancel: cancel}
	d.invert.Store(inverse)
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer cancel()
		defer func() {
			if ctx.Err() == nil {
				d.failed.Store(true)
			}
		}()
		args := []string{"-I", "-u", script}
		if auto {
			args = append(args, "--adaptive")
		} else if fast {
			args = append(args, "--fast")
		}
		cmd := exec.CommandContext(ctx, python, args...)
		hide(cmd)
		if log, err := os.OpenFile(filepath.Join(folder, "AI.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600); err == nil {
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
		defer func() {
			in.Close()
			if cmd.Process != nil {
				cmd.Process.Kill()
			}
			cmd.Wait()
		}()
		timer := time.AfterFunc(60*time.Second, func() { cmd.Process.Kill() })
		defer timer.Stop()
		scan := bufio.NewScanner(out)
		for scan.Scan() {
			if scan.Text() == "READY" {
				d.ready.Store(true)
				break
			}
		}
		timer.Stop()
		if !d.ready.Load() {
			return
		}
		interval := 180 * time.Millisecond
		if fast {
			interval = 85 * time.Millisecond
		}
		if auto {
			interval = 110 * time.Millisecond
		}
		tick := time.NewTicker(interval)
		defer tick.Stop()
		var prev time.Time
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			f := s.current()
			if f == nil {
				d.last.Store(nil)
				continue
			}
			if !f.stamp.After(prev) {
				continue
			}
			prev = f.stamp
			var head [9]byte
			binary.LittleEndian.PutUint32(head[:], uint32(f.w))
			binary.LittleEndian.PutUint32(head[4:], uint32(f.h))
			if d.invert.Load() {
				head[8] = 1
			}
			start := time.Now()
			timer.Reset(15 * time.Second)
			if _, e = in.Write(head[:]); e != nil {
				return
			}
			if n, err := in.Write(f.pix); err != nil || n != len(f.pix) {
				return
			}
			if !scan.Scan() {
				return
			}
			timer.Stop()
			var boxes []detection
			if json.Unmarshal(scan.Bytes(), &boxes) != nil || len(boxes) > 32 {
				return
			}
			d.source.Store(f)
			d.last.Store(&inference{boxes, f.stamp, int(time.Since(start).Milliseconds())})
		}
	}()
	return d
}
