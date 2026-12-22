// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"net"
	"net/netip"
	"time"
)

type wifiProfile struct {
	GUID [16]byte
	Name string
}

const guideIP = "192.168.42.1"

func camera(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil || !a.Is4() || !a.IsPrivate() {
		return ""
	}
	return ip
}
func target() string {
	if camera(prefs.Camera) == "" {
		return guideIP
	}
	return prefs.Camera
}
func localIP(ip string) net.IP {
	c, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(ip), Port: 8554})
	if e != nil {
		return nil
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP
}
func nightColor(c int) int {
	l := ((c>>16)*77 + ((c>>8)&255)*150 + (c&255)*29) >> 8
	if c == mint || c == gold || c == red {
		l = 190
	}
	return l << 16
}

var tinted, original *frame

func nightFrame(f *frame) *frame {
	if f == original {
		return tinted
	}
	b := make([]byte, len(f.pix))
	for i := 0; i < len(b); i += f.stride {
		for j := i; j < i+f.w*3; j += 3 {
			b[j+2] = byte((int(f.pix[j])*29 + int(f.pix[j+1])*150 + int(f.pix[j+2])*77) >> 8)
		}
	}
	original = f
	tinted = &frame{f.w, f.h, f.stride, b, f.stamp}
	return tinted
}

type motionState struct {
	last        time.Time
	prev        [48 * 36]int
	hits        int
	until, cool time.Time
	active      bool
}

var events motionState

func (d *motionState) detect(f *frame) bool {
	if f.stamp.Sub(d.last) < 150*time.Millisecond {
		return false
	}
	reset := d.last.IsZero() || f.stamp.Sub(d.last) > time.Second
	d.last = f.stamp
	changed := 0
	for i := range d.prev {
		p := (i/48*f.h/36)*f.stride + 3*(i%48*f.w/48)
		v := (int(f.pix[p]) + 2*int(f.pix[p+1]) + int(f.pix[p+2])) / 4
		delta := v - d.prev[i]
		d.prev[i] = v
		if delta > 28 || delta < -28 {
			changed++
		}
	}
	if reset || changed < 24 || changed > 1100 {
		d.hits = 0
		return false
	}
	d.hits++
	return d.hits >= 2
}

const (
	bg    = 0x101319
	panel = 0x1c2028
	box   = 0x2a303b
	white = 0xeaf0f5
	muted = 0x9caec0
	mint  = 0xff704e
	red   = 0xff776e
	gold  = 0xffc167
)

func stopEvents() {
	if events.active {
		finishEvent()
		events = motionState{}
		clips.reset(0)
	}
}
func finishEvent() {
	if events.until.IsZero() {
		return
	}
	events.until = time.Time{}
	events.cool = time.Now().Add(5 * time.Second)
	clips.mu.Lock()
	list := append([]sample(nil), clips.list...)
	clips.mu.Unlock()
	if len(list) < 2 {
		return
	}
	path := filename("-event.mp4")
	if aiClips {
		path = filename("-ai.mp4")
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		if encodeList(list, path) != nil {
			note("Errore MP4. Verifica spazio e cartella")
		} else {
			note("MP4 salvato in Termolume")
		}
	}()
}
func eventTick(f *frame) {
	if !events.active {
		return
	}
	if f == nil {
		finishEvent()
		clips.reset(15)
		events.last = time.Time{}
		return
	}
	clips.add(f)
	moved := triggered
	if !aiClips {
		moved = events.detect(f)
	}
	if !events.until.IsZero() {
		if !f.stamp.Before(events.until) {
			finishEvent()
		}
		return
	}
	if moved && f.stamp.After(events.cool) {
		events.until = f.stamp.Add(10 * time.Second)
	}
}

var aiClips bool
var clips ring
