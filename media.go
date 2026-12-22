// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

const streamURL = "rtsp://192.168.42.1:8554/video"

var engine, folder string
var workers sync.WaitGroup
var notices = make(chan string, 16)

func note(s string) {
	select {
	case notices <- s:
	default:
	}
}

type frame struct {
	w, h, stride int
	pix          []byte
	stamp        time.Time
}

func readBMP(r io.Reader) (*frame, error) {
	var head [54]byte
	if _, e := io.ReadFull(r, head[:]); e != nil {
		return nil, e
	}
	u := func(i int) int { return int(binary.LittleEndian.Uint32(head[i:])) }
	w, h := u(18), u(22)
	stride := (w*3 + 3) &^ 3
	if string(head[:2]) != "BM" || u(10) != 54 || u(14) != 40 || w < 1 || w > 4096 || h < 1 || h > 4096 || u(28)&65535 != 24 || u(30) != 0 || u(2) != 54+stride*h {
		return nil, fmt.Errorf("BMP non supportato")
	}
	f := &frame{w, h, stride, make([]byte, stride*h), time.Time{}}
	_, e := io.ReadFull(r, f.pix)
	f.stamp = time.Now()
	return f, e
}
func snapshot(f *frame, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, f.w, f.h))
	for y := 0; y < f.h; y++ {
		for x := 0; x < f.w; x++ {
			i := (f.h-1-y)*f.stride + x*3
			j := (y*f.w + x) * 4
			img.Pix[j] = f.pix[i+2]
			img.Pix[j+1] = f.pix[i+1]
			img.Pix[j+2] = f.pix[i]
			img.Pix[j+3] = 255
		}
	}
	out, e := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	e = png.Encode(out, img)
	end := out.Close()
	if e != nil {
		return e
	}
	return end
}
func filename(ext string) string {
	return filepath.Join(folder, "TE425S-"+time.Now().Format("20060102-150405-000")+ext)
}

type session struct {
	local   bool
	ended   atomic.Bool
	waiting atomic.Bool
	last    atomic.Pointer[frame]
	count   atomic.Uint64
	attempt atomic.Int32
	cancel  context.CancelFunc
}

func (s *session) current() *frame {
	f := s.last.Load()
	if f != nil && time.Since(f.stamp) < 1800*time.Millisecond {
		return f
	}
	return nil
}
func start() *session           { return watch(streamURL) }
func watch(url string) *session { return watchReady(url, nil) }
func guideRoute() bool {
	// UDP connect selects the route. No datagrams are sent.
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(192, 168, 42, 1), Port: 8554})
	if err != nil {
		return false
	}
	defer c.Close()
	return guideAddress(c.LocalAddr().(*net.UDPAddr).IP)
}
func guideAddress(ip net.IP) bool {
	a := ip.To4()
	return a != nil && a[0] == 192 && a[1] == 168 && a[2] == 42 && a[3] > 1 && a[3] < 255
}
func watchReady(url string, ready func() bool) *session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &session{cancel: cancel}
	workers.Add(1)
	go func() {
		defer workers.Done()
		for ctx.Err() == nil {
			if ready != nil && !ready() {
				s.waiting.Store(true)
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Second):
					continue
				}
			}
			s.waiting.Store(false)
			s.attempt.Add(1)
			s.receive(ctx, url)
			s.last.Store(nil)
			history.mu.Lock()
			n := history.duration
			history.mu.Unlock()
			if ctx.Err() == nil {
				history.reset(n)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
	return s
}
func (s *session) receive(parent context.Context, url string) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	cmd := exec.CommandContext(ctx, engine, "-nostdin", "-hide_banner", "-loglevel", "error", "-rtsp_transport", "tcp", "-timeout", "6000000", "-analyzeduration", "300000", "-probesize", "131072", "-flags", "low_delay", "-threads", "1", "-i", url, "-map", "0:v:0", "-an", "-threads", "1", "-fps_mode", "passthrough", "-pix_fmt", "bgr24", "-c:v", "bmp", "-f", "image2pipe", "pipe:1")
	hide(cmd)
	out, e := cmd.StdoutPipe()
	if e != nil || cmd.Start() != nil {
		note("Avvio del motore video fallito")
		return
	}
	timer := time.AfterFunc(12*time.Second, cancel)
	defer timer.Stop()
	for {
		f, e := readBMP(out)
		if e != nil {
			break
		}
		timer.Reset(6 * time.Second)
		s.last.Store(f)
		history.add(f)
		s.count.Add(1)
	}
	cancel()
	cmd.Wait()
}

type recording struct {
	stop    chan struct{}
	done    chan struct{}
	started time.Time
}

func record(s *session, path string) *recording {
	first := s.current()
	if first == nil {
		return nil
	}
	rec := &recording{make(chan struct{}), make(chan struct{}), time.Now()}
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer close(rec.done)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		cmd := exec.CommandContext(ctx, engine, "-nostdin", "-loglevel", "error", "-n", "-f", "rawvideo", "-pixel_format", "bgr24", "-video_size", fmt.Sprintf("%dx%d", first.w, first.h), "-framerate", "25", "-i", "pipe:0", "-vf", "vflip,pad=ceil(iw/2)*2:ceil(ih/2)*2", "-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency", "-crf", "17", "-pix_fmt", "yuv420p", "-movflags", "+frag_keyframe+empty_moov+default_base_moof", "-g", "25", path)
		hide(cmd)
		in, e := cmd.StdinPipe()
		if e != nil || cmd.Start() != nil {
			note("Avvio registrazione fallito")
			return
		}
		timer := time.AfterFunc(10*time.Second, cancel)
		defer timer.Stop()
		tick := time.NewTicker(40 * time.Millisecond)
		defer tick.Stop()
		f := first
		failed := false
		interrupted := false
	loop:
		for {
			if f == nil || f.w != first.w || f.h != first.h {
				interrupted = true
				break
			}
			f = annotated(f, marks.Load())
			if f.stride == f.w*3 {
				_, e = in.Write(f.pix)
			} else {
				for y := 0; y < f.h; y++ {
					_, e = in.Write(f.pix[y*f.stride : y*f.stride+3*f.w])
					if e != nil {
						break
					}
				}
			}
			if e != nil {
				failed = true
				break
			}
			timer.Reset(10 * time.Second)
			select {
			case <-rec.stop:
				break loop
			case <-tick.C:
				f = s.current()
			}
		}
		in.Close()
		e = cmd.Wait()
		if failed || e != nil {
			note("Errore MP4. Verifica spazio e cartella")
		} else if interrupted {
			note("Segnale perso. Clip chiusa, riavvia REC")
		} else {
			note("MP4 salvato in Termolume")
		}
	}()
	return rec
}

type setting struct {
	name       string
	labels     []string
	values     []byte
	cmdA, cmdB byte
}

var controls = []setting{
	{"Palette", []string{"Bianco caldo", "Nero caldo", "Rosso caldo", "Ferro", "Blu caldo", "Verde caldo"}, []byte{0, 9, 11, 2, 4, 5}, 0, 4},
	{"Luminosità", []string{"1", "2", "3", "4", "5"}, []byte{1, 2, 3, 4, 5}, 3, 9},
	{"Contrasto", []string{"1", "2", "3", "4", "5"}, []byte{1, 2, 3, 4, 5}, 3, 10},
	{"Zoom", []string{"1×", "2×"}, []byte{10, 20}, 0, 0}}

func request(i, v int) (*http.Request, error) {
	if i < 0 || i >= len(controls) || v < 0 || v >= len(controls[i].values) {
		return nil, fmt.Errorf("valore fuori intervallo")
	}
	c := controls[i]
	n := c.values[v]
	method, route, typ := "POST", "files/customdata", "application/customdata"
	data := []byte{85, 170, 7, 2, c.cmdA, c.cmdB, 0, 0, 0, n, 7 ^ 2 ^ c.cmdA ^ c.cmdB ^ n, 240}
	if i == 3 {
		method, route, typ = "PUT", "camera/seekzoom", "application/json"
		data = []byte(fmt.Sprintf(`{"value":"%d"}`, n))
	}
	r, e := http.NewRequest(method, "http://192.168.42.1/api/v1/"+route, bytes.NewReader(data))
	if e == nil {
		r.Header.Set("Content-Type", typ)
	}
	return r, e
}

var apiBusy atomic.Bool

func send(i, v int) {
	if !apiBusy.CompareAndSwap(false, true) {
		note("Attendi la risposta del visore")
		return
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer apiBusy.Store(false)
		r, e := request(i, v)
		if e != nil {
			return
		}
		client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, e := client.Do(r)
		if e != nil {
			note("Nessuna risposta dal visore")
			return
		}
		res.Body.Close()
		note(fmt.Sprintf("HTTP %d", res.StatusCode))
	}()
}
