// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

type track struct {
	detection
	id    int
	text  string
	color int
}
type overlay struct {
	stamp  time.Time
	tracks []track
}

var marks atomic.Pointer[overlay]
var serial int
var wildlife bool

func category(i int, english bool) string {
	if wildlife {
		if english {
			return [4]string{"Animal", "Person", "Vehicle", ""}[i]
		}
		return [4]string{"Animale", "Persona", "Veicolo", ""}[i]
	}
	if english {
		return [4]string{"Car", "Cat", "Dog", "Person"}[i]
	}
	return [4]string{"Auto", "Gatto", "Cane", "Persona"}[i]
}
func iou(a, b detection) float64 {
	inter := max(0., min(a.R, b.R)-max(a.L, b.L)) * max(0., min(a.B, b.B)-max(a.T, b.T))
	return inter / ((a.R-a.L)*(a.B-a.T) + (b.R-b.L)*(b.B-b.T) - inter)
}

// Retain unmatched IDs briefly, but never render a predicted box without a detection.
type lastSeen struct {
	track
	seen time.Time
}

var memory []lastSeen

func trackFrame(r *inference, english bool) {
	if r == nil || time.Since(r.stamp) > time.Second {
		marks.Store(nil)
		memory = nil
		return
	}
	prev := marks.Load()
	if prev != nil && prev.stamp.Equal(r.stamp) {
		return
	}
	if prev == nil || r.stamp.Before(prev.stamp) {
		memory = nil
	}
	next := &overlay{stamp: r.stamp}
	var current []detection
	for _, d := range r.boxes {
		if d.usable() && !(wildlife && d.C == 3) {
			current = append(current, d)
		}
	}
	type pair struct {
		i, j  int
		score float64
	}
	var pairs []pair
	for i, d := range current {
		for j, old := range memory {
			age := r.stamp.Sub(old.seen)
			if age > 650*time.Millisecond || old.C != d.C {
				continue
			}
			overlap := iou(old.detection, d)
			if overlap < .16 {
				continue
			}
			pairs = append(pairs, pair{i, j, overlap / (1 + age.Seconds())})
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].score > pairs[j].score })
	used := make([]bool, len(memory))
	ids := make([]int, len(current))
	for _, p := range pairs {
		if used[p.j] || ids[p.i] != 0 {
			continue
		}
		old := memory[p.j]
		used[p.j] = true
		ids[p.i] = old.id
		d := &current[p.i]
		if old.seen.Equal(prev.stamp) && iou(old.detection, *d) > .5 {
			const k = .3
			d.L += k * (old.L - d.L)
			d.R += k * (old.R - d.R)
			d.T += k * (old.T - d.T)
			d.B += k * (old.B - d.B)
		}
	}
	var keep []lastSeen
	for i, d := range current {
		id := ids[i]
		if id == 0 {
			serial++
			id = serial
		}
		color := [4]int{0x71c8ff, 0xffcb70, 0x78edc6, 0xff845b}[d.C]
		t := track{d, id, fmt.Sprintf("%s #%d %.0f%%", category(d.C, english), id, d.S*100), color}
		next.tracks = append(next.tracks, t)
		keep = append(keep, lastSeen{t, r.stamp})
	}
	for j, old := range memory {
		if !used[j] && r.stamp.Sub(old.seen) <= 650*time.Millisecond && len(keep) < 96 {
			keep = append(keep, old)
		}
	}
	memory = keep
	marks.Store(next)
}
func (o *overlay) visible(f *frame) bool {
	return o != nil && f != nil && len(o.tracks) > 0 && f.stamp.Sub(o.stamp) <= 850*time.Millisecond && o.stamp.Sub(f.stamp) <= 350*time.Millisecond
}

// Each glyph has five columns of seven pixels, top bit first.
var glyph = map[rune][5]byte{
	'?': {32, 64, 69, 72, 48}, 'J': {2, 1, 1, 126, 64}, 'K': {127, 8, 20, 34, 65}, 'Q': {62, 65, 69, 66, 61}, 'W': {126, 1, 14, 1, 126}, 'X': {99, 20, 8, 20, 99}, 'Y': {112, 8, 7, 8, 112}, 'Z': {67, 69, 73, 81, 97},
	'A': {63, 72, 72, 72, 63}, 'B': {127, 73, 73, 73, 54}, 'C': {62, 65, 65, 65, 34}, 'D': {127, 65, 65, 34, 28}, 'E': {127, 73, 73, 73, 65}, 'F': {127, 72, 72, 72, 64}, 'G': {62, 65, 73, 73, 46}, 'H': {127, 8, 8, 8, 127}, 'I': {65, 65, 127, 65, 65}, 'L': {127, 1, 1, 1, 1}, 'M': {127, 32, 16, 32, 127}, 'N': {127, 32, 16, 8, 127}, 'O': {62, 65, 65, 65, 62}, 'P': {127, 72, 72, 72, 48}, 'R': {127, 72, 76, 74, 49}, 'S': {50, 73, 73, 73, 38}, 'T': {64, 64, 127, 64, 64}, 'U': {126, 1, 1, 1, 126}, 'V': {124, 2, 1, 2, 124},
	'0': {62, 69, 73, 81, 62}, '1': {0, 33, 127, 1, 0}, '2': {33, 67, 69, 73, 49}, '3': {34, 65, 73, 73, 54}, '4': {12, 20, 36, 127, 4}, '5': {114, 81, 81, 81, 78}, '6': {62, 73, 73, 73, 38}, '7': {64, 71, 72, 80, 96}, '8': {54, 73, 73, 73, 54}, '9': {50, 73, 73, 73, 62}, '#': {20, 127, 20, 127, 20}, '%': {99, 100, 8, 19, 99},
}

func (f *frame) paint(x, y, w, h, c int) {
	for j := max(0, y); j < min(y+h, f.h); j++ {
		off := (f.h - 1 - j) * f.stride
		for i := max(0, x); i < min(f.w, x+w); i++ {
			p := off + i*3
			f.pix[p] = byte(c)
			f.pix[p+1] = byte(c >> 8)
			f.pix[p+2] = byte(c >> 16)
		}
	}
}
func annotated(f *frame, o *overlay) *frame {
	if !o.visible(f) {
		return f
	}
	copyFrame := *f
	copyFrame.pix = append([]byte(nil), f.pix...)
	out := &copyFrame
	for _, d := range o.tracks {
		x, y := int(d.L*float64(f.w)), int(d.T*float64(f.h))
		right, bottom := int(math.Ceil(d.R*float64(f.w))), int(math.Ceil(d.B*float64(f.h)))
		lines := strings.Split(d.text, "\n")
		longest := len(lines[0])
		for _, line := range lines {
			longest = max(longest, len(line))
		}
		s := max(1, min(4, (f.w+120)/360, f.w/(6*longest+4)))
		if len(lines) > 1 {
			s = min(s, max(1, f.w/(3*(6*longest+4))))
		}
		border := max(2, s)
		out.paint(x, y, right-x, border, d.color)
		out.paint(x, bottom-border, right-x, border, d.color)
		out.paint(x, y, border, bottom-y, d.color)
		out.paint(right-border, y, border, bottom-y, d.color)
		scale := s
		baseX, baseY := x, max(0, y-11*s*len(lines))
		for j, line := range lines {
			y = baseY + j*11*s
			if j > 0 {
				s = max(1, s-1)
			}
			width := (len(line)*6 + 3) * s
			x = max(0, min(baseX, f.w-width))
			if len(lines) > 1 {
				x = max(0, min(baseX, f.w-(longest*6+3)*scale))
			}
			out.paint(x, y, width, 11*s, 0x070b10)
			for i, ch := range strings.ToUpper(line) {
				for col, bits := range glyph[ch] {
					for row := 0; row < 7; row++ {
						if bits&(64>>row) != 0 {
							out.paint(x+(2+i*6+col)*s, y+(2+row)*s, s, s, d.color)
						}
					}
				}
			}
		}
	}
	return out
}
