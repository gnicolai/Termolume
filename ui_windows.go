// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var procs = map[string]*syscall.LazyProc{}

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	p := procs[n]
	if p == nil {
		p = d.NewProc(n)
		procs[n] = p
	}
	r, _, _ := p.Call(a...)
	return r
}
func us(n string, a ...uintptr) uintptr { return call(u, n, a...) }
func gd(n string, a ...uintptr) uintptr { return call(g, n, a...) }
func ptr[T any](v *T) uintptr           { return uintptr(unsafe.Pointer(v)) }

var pool = map[string]*uint16{}

func ws(s string) uintptr {
	v := pool[s]
	if v == nil {
		v, _ = syscall.UTF16PtrFromString(s)
		pool[s] = v
	}
	return ptr(v)
}

type rect struct{ l, t, r, b int32 }
type wc struct {
	style                                  uint32
	fn                                     uintptr
	ce, we                                 int32
	instance, icon, cursor, bg, menu, name uintptr
}
type paint struct {
	dc              uintptr
	erase           int32
	r               rect
	restore, update int32
	more            [32]byte
}
type message struct {
	hw         uintptr
	id         uint32
	wp, lp     uintptr
	t, x, y, z uint32
}
type bitmap struct {
	size         uint32
	w, h         int32
	planes, bits uint16
	other        [6]uint32
}
type button struct{ x, y, w, h, id int }

var buttons []button
var hwnd, dc uintptr
var fonts = map[int]uintptr{}
var width, height, hover int

func color(c int) uintptr {
	if prefs.Night {
		c = nightColor(c)
	}
	return uintptr(c&0xff00 | (c&255)<<16 | (c >> 16))
}
func fill(x, y, w, h, c int) {
	if w <= 0 || h <= 0 {
		return
	}
	r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	brush := gd("CreateSolidBrush", color(c))
	us("FillRect", dc, ptr(&r), brush)
	gd("DeleteObject", brush)
}
func label(x, y, w, h int, s string, size, c int, center bool) {
	f := fonts[size]
	if f == 0 {
		weight := uintptr(400)
		if size >= 16 || size == 12 {
			weight = 600
		}
		f = gd("CreateFontW", uintptr(-size), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, ws("Segoe UI"))
		fonts[size] = f
	}
	gd("SelectObject", dc, f)
	gd("SetTextColor", dc, color(c))
	r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	flag := uintptr(0x20 | 4 | 0x800 | 0x8000)
	if center {
		flag++
	}
	p, _ := syscall.UTF16PtrFromString(tr(s))
	us("DrawTextW", dc, ptr(p), ^uintptr(0), ptr(&r), flag)
	runtime.KeepAlive(p)
}
func btn(id, x, y, w, h int, s string, c int, enabled bool) {
	ink := white
	if c == mint || c == gold || c == red {
		ink = bg
	}
	if !enabled {
		ink = 0x748393
		c = 0x1b2530
	} else {
		buttons = append(buttons, button{x, y, w, h, id})
		if hover == id {
			c = 0xffc19c
			ink = bg
		}
	}
	fill(x, y, w, h, c)
	label(x+2, y, w-4, h, s, 14, ink, true)
}

var ses *session
var rec *recording
var full, remote bool
var priorStyle uintptr
var prior rect
var values = [4]int{0, 2, 2, 0}
var delay = 50
var fps float64
var previous uint64
var lastCheck time.Time
var info = "Collega il PC al Wi-Fi del visore, poi premi Connetti."
var shown *frame
var pending []*frame
var newest *frame

func frameForDisplay(f *frame) *frame {
	if f == nil {
		pending = nil
		shown = nil
		newest = nil
		return nil
	}
	if newest != f {
		pending = append(pending, f)
		newest = f
	}
	for len(pending) > 0 && (time.Since(pending[0].stamp) >= time.Duration(delay)*time.Millisecond || len(pending) > 12) {
		shown = pending[0]
		pending = pending[1:]
	}
	return shown
}
func picture(x, y, w, h int, f *frame) {
	fill(x, y, w, h, 0x05080c)
	if f == nil {
		title := "In attesa del visore"
		sub := "Wi-Fi diretto    /    RTSP su TCP"
		if ses != nil {
			title = "Connessione in corso"
			sub = fmt.Sprintf(lang("Tentativo %d   ·   Verifica la rete del visore e chiudi VLC", "Attempt %d   ·   Check device Wi-Fi and close VLC"), ses.attempt.Load())
		}
		if ses != nil && ses.waiting.Load() {
			sub = lang("Verifica il Wi-Fi del visore e il profilo in Opzioni", "Check camera Wi-Fi and profile in Options")
		}
		for i, v := range []int{14, 26, 44, 32, 20} {
			fill(x+w/2-24+10*i, y+h/2-65+(44-v)/2, 6, v, mint)
		}
		label(x, y+h/2-8, w, 36, title, 23, white, true)
		label(x, y+h/2+32, w, 26, sub, 14, muted, true)
		return
	}
	if prefs.Night && f != logo {
		f = nightFrame(f)
	}
	scale := math.Min(float64(w)/float64(f.w), float64(h)/float64(f.h))
	a, b := int(float64(f.w)*scale), int(float64(f.h)*scale)
	bi := bitmap{size: 40, w: int32(f.w), h: int32(f.h), planes: 1, bits: 24}
	gd("SetStretchBltMode", dc, 3)
	gd("StretchDIBits", dc, uintptr(x+(w-a)/2), uintptr(y+(h-b)/2), uintptr(a), uintptr(b), 0, 0, uintptr(f.w), uintptr(f.h), ptr(&f.pix[0]), ptr(&bi), 0, 0xcc0020)
	runtime.KeepAlive(f)
}
func draw() {
	var ps paint
	target := us("BeginPaint", hwnd, ptr(&ps))
	defer us("EndPaint", hwnd, ptr(&ps))
	var r rect
	us("GetClientRect", hwnd, ptr(&r))
	width, height = int(r.r), int(r.b)
	w, h := width, height
	if w <= 0 || h <= 0 {
		return
	}
	dc = gd("CreateCompatibleDC", target)
	buf := gd("CreateCompatibleBitmap", target, uintptr(w), uintptr(h))
	old := gd("SelectObject", dc, buf)
	gd("SetBkMode", dc, 1)
	buttons = nil
	var f *frame
	if ses != nil {
		f = ses.current()
	}
	live := f != nil
	if review != nil {
		drawReview(w, h)
	} else if full {
		render(0, 0, w, h, frameForDisplay(f))
		if rec != nil {
			label(0, 0, 110, 40, "● REC", 16, red, true)
		}
	} else {
		fill(0, 0, w, h, bg)
		if logo != nil {
			picture(18, 13, 38, 38, logo)
		}
		label(66, 0, 152, 64, "Termolume", 23, white, false)
		btn(100, 211, 16, 72, 32, "AI", selected(tab == 4 || model != nil), true)
		btn(91, 291, 16, 104, 32, lang("Opzioni", "Options"), selected(tab == 3), true)
		autoText, autoColor := "Auto OFF", box
		if prefs.AutoLive {
			autoText, autoColor = "Auto ON", mint
		}
		btn(48, w-478, 16, 96, 32, autoText, autoColor, !localView())
		btn(49, w-376, 16, 60, 32, lang("EN", "IT"), box, true)
		st, c := "DISCONNESSO", muted
		if ses != nil {
			st, c = "CONNESSIONE", gold
			if ses.waiting.Load() {
				st = lang("ATTESA RETE", "WAITING FOR LAN")
			}
		}
		if live {
			st, c = "IN DIRETTA", mint
		}
		if localView() {
			st = "FILE"
			if ses.ended.Load() {
				st = lang("ERRORE FILE", "FILE ERROR")
			}
		}
		label(w-310, 0, 138, 64, st, 12, c, true)
		text := "Connetti"
		bc := mint
		if ses != nil {
			text = "Disconnetti"
			bc = box
		}
		if localView() {
			text = lang("Chiudi file", "Close file")
		}
		btn(1, w-165, 13, 145, 38, text, bc, true)
		side := w - 294
		render(18, 64, side-32, h-64-138, frameForDisplay(f))
		stat := "RTSP   /   TCP"
		if live {
			stat = fmt.Sprintf("%d × %d     ·     %.1f fps", f.w, f.h, fps)
		}
		if events.active {
			if aiClips {
				stat += "  ·  AI"
			} else {
				stat += "  ·  MOTION"
			}
			if !events.until.IsZero() {
				stat += " REC"
			}
		}
		label(22, h-138, side-220, 36, stat, 14, muted, false)
		label(side-210, h-138, 192, 36, fmt.Sprintf("Buffer   %d ms", delay), 14, mint, true)
		btn(2, 18, h-94, 144, 42, "Foto PNG", box, live)
		txt := "Registra MP4"
		rc := box
		if rec != nil {
			secs := int(time.Since(rec.started).Seconds())
			txt = fmt.Sprintf("Stop   %02d:%02d", secs/60, secs%60)
			rc = red
		}
		btn(3, 170, h-94, 154, 42, txt, rc, live || rec != nil)
		btn(4, 332, h-94, side-464, 42, "F11", box, true)
		btn(98, side-124, h-94, 110, 42, lang("Apri file", "Open file"), box, true)
		fill(side, 64, 276, h-110, panel)
		x := side + 16
		tabs(x, h, live)
		label(20, h-44, w-40, 41, info, 14, muted, false)
	}
	gd("BitBlt", target, 0, 0, uintptr(w), uintptr(h), dc, 0, 0, 0xcc0020)
	gd("SelectObject", dc, old)
	gd("DeleteObject", buf)
	gd("DeleteDC", dc)
}
func stopRec() {
	if rec != nil {
		close(rec.stop)
		rec = nil
		info = "Salvataggio MP4 in corso..."
	}
}
func disconnect() {
	stopAI()
	allowJoin.Store(false)
	stopEvents()
	original = nil
	tinted = nil
	stopRec()
	history.reset(0)
	window = 0
	status = state{}
	compare = [6]*frame{}
	clean = nil
	seen = nil
	priorStamp = time.Time{}
	if ses != nil {
		ses.cancel()
		ses = nil
	}
	remote = false
	frameForDisplay(nil)
	info = "Disconnesso"
}
func fullscreen() {
	idx := ^uintptr(15)
	if !full {
		priorStyle = us("GetWindowLongW", hwnd, idx)
		us("GetWindowRect", hwnd, ptr(&prior))
		mi := struct {
			size    uint32
			r, work rect
			flags   uint32
		}{size: 40}
		if us("GetMonitorInfoW", us("MonitorFromWindow", hwnd, 2), ptr(&mi)) == 0 {
			return
		}
		us("SetWindowLongW", hwnd, idx, 0x90000000)
		us("SetWindowPos", hwnd, 0, uintptr(mi.r.l), uintptr(mi.r.t), uintptr(mi.r.r-mi.r.l), uintptr(mi.r.b-mi.r.t), 0x24)
	} else {
		us("SetWindowLongW", hwnd, idx, priorStyle)
		us("SetWindowPos", hwnd, 0, uintptr(prior.l), uintptr(prior.t), uintptr(prior.r-prior.l), uintptr(prior.b-prior.t), 0x24)
	}
	full = !full
}
func action(id int) {
	var f *frame
	if ses != nil {
		f = ses.current()
	}
	if id == 98 {
		chooseFile()
		return
	}
	if localView() && (id == 48 || id == 96) {
		return
	}
	if id == 120 {
		beginReview()
		return
	}
	if id >= 100 {
		aiAction(id, f)
		return
	}
	if id == 91 {
		tab = 3
		editing = false
		return
	}
	if id >= 92 {
		settingAction(id)
		return
	}
	if id != 0 {
		editing = false
	}
	if (localView() || target() != guideIP) && (id == 20 || id == 53 || id >= 30 && id <= 41) {
		return
	}
	switch id {
	case 48:
		if !prefs.AutoLive && us("MessageBoxW", hwnd, ws(lang("Avviare la diretta all’apertura? Se hai salvato il profilo Wi-Fi in Opzioni, Termolume proverà a ricollegarlo quando la scheda è libera. Senza profilo il nome rete non viene verificato.", "Start live view on launch? A profile saved in Options will be retried on an idle adapter. Without a profile the network name is not checked.")), ws("Auto"), 0x124) != 6 {
			return
		}
		prefs.AutoLive = !prefs.AutoLive
		if !prefs.AutoLive {
			allowJoin.Store(false)
		}
		savePrefs()
		if prefs.AutoLive && ses == nil {
			action(1)
		}
		if !prefs.AutoLive && ses != nil && ses.waiting.Load() {
			disconnect()
		}
	case 1:
		if ses != nil {
			disconnect()
		} else {
			maxGap = 0
			ip := target()
			url := "rtsp://" + ip + ":8554/video"
			if prefs.AutoLive {
				allowJoin.Store(true)
				ses = watchReady(url, autoReady(ip, prefs.Wifi))
			} else {
				ses = watch(url)
			}
			lastCheck = time.Now()
			previous = 0
			fps = 0
			info = "Riconnessione automatica attiva. F11 per lo schermo intero."
		}
	case 2:
		if f != nil {
			if shown != nil && !shown.stamp.Before(f.stamp.Add(-350*time.Millisecond)) {
				f = shown
			}
			f = annotated(f, marks.Load())
			workers.Add(1)
			go func() {
				defer workers.Done()
				if snapshot(f, filename(".png")) != nil {
					note("Errore di salvataggio PNG")
				} else {
					note("PNG salvato in Termolume")
				}
			}()
		}
	case 3:
		if rec != nil {
			stopRec()
		} else if f != nil {
			rec = record(ses, filename(".mp4"))
			info = "Registrazione locale a 25 fps, senza audio"
		}
	case 4:
		fullscreen()
	case 5:
		exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), folder).Start()
	case 10, 11, 12, 13:
		delay = []int{0, 50, 100, 250}[id-10]
	case 20:
		if remote {
			remote = false
		} else if f != nil {
			remote = us("MessageBoxW", hwnd, ws(lang("Solo Invia cambia le impostazioni del visore. Verifica la rete prima di continuare.", "Only Send changes device settings. Check the Wi-Fi network before continuing.")), ws("Guide TE425S"), 0x134) == 6
		}
	default:
		if id >= 49 {
			extra(id, f)
			return
		}
		if id >= 30 && id <= 41 {
			i := (id - 30) / 3
			n := len(controls[i].values)
			switch (id - 30) % 3 {
			case 0:
				values[i] = (values[i] + n - 1) % n
			case 1:
				values[i] = (values[i] + 1) % n
			case 2:
				if !remote || f == nil {
					return
				}
				send(i, values[i])
				info = "Invio al visore..."
			}
		}
	}
}
func hit(p uintptr) int {
	x, y := int(p&65535), int((p>>16)&65535)
	for _, b := range buttons {
		if x >= b.x && x < b.x+b.w && y >= b.y && y < b.y+b.h {
			return b.id
		}
	}
	return 0
}
func wnd(h, m, w, l uintptr) uintptr {
	if taskbarMsg != 0 && m == taskbarMsg && tray.Icon != 0 {
		trayOK = notify(0)
		if !trayOK {
			restore()
		}
		return 0
	}
	if review != nil && reviewInput(h, m, w, l) {
		return 0
	}
	switch m {
	case trayMsg:
		trayClick(l)
		return 0
	case 0x5:
		if w == 1 && trayOK {
			us("ShowWindow", h, 0)
		}
		return 0
	case 0x102:
		if editing {
			switch {
			case w == 8 && len(editIP) > 0:
				editIP = editIP[:len(editIP)-1]
			case w == 13:
				settingAction(94)
			case (w == 46 || w >= 48 && w <= 57) && len(editIP) < 15:
				editIP += string(rune(w))
			}
			us("InvalidateRect", h, 0, 0)
		}
		return 0
	case 0x24:
		p := (*[10]int32)(unsafe.Pointer(l))
		p[6] = 900
		p[7] = 700
		return 0
	case 0x14:
		return 1
	case 0xf:
		if hwnd != 0 {
			draw()
			return 0
		}
	case 0x200:
		prevHover := hover
		hover = hit(l)
		if prevHover != hover {
			us("InvalidateRect", h, 0, 0)
		}
		if hover != 0 {
			us("SetCursor", us("LoadCursorW", 0, 32649))
		}
		return 0
	case 0x202:
		action(hit(l))
		us("InvalidateRect", h, 0, 0)
		return 0
	case 0x203:
		if full || int(l>>16) >= 64 && int(l&65535) < width-310 && int(l>>16) < height-138 {
			fullscreen()
		}
		return 0
	case 0x100:
		if w == 67 && !editing && us("GetKeyState", 17)&0x8000 == 0 && l&(1<<30) == 0 {
			beginReview()
			us("InvalidateRect", h, 0, 0)
			return 0
		}
		if w == 86 && us("GetKeyState", 17)&0x8000 != 0 && l&(1<<30) == 0 {
			pasteImage()
			us("InvalidateRect", h, 0, 0)
			return 0
		}
		if w == 79 && us("GetKeyState", 17)&0x8000 != 0 && l&(1<<30) == 0 {
			chooseFile()
			us("InvalidateRect", h, 0, 0)
			return 0
		}
		if editing {
			if w == 27 {
				settingAction(95)
				us("InvalidateRect", h, 0, 0)
			}
			return 0
		}
		if w == 65 && !full {
			action(100)
			us("InvalidateRect", h, 0, 0)
			return 0
		}
		if w == 78 && l&(1<<30) == 0 {
			action(92)
			us("InvalidateRect", h, 0, 0)
			return 0
		}
		if w == 27 && !full {
			compare = [6]*frame{}
			us("InvalidateRect", h, 0, 0)
		}
		if l&(1<<30) == 0 && (w == 122 || w == 27 && full) {
			fullscreen()
		}
		return 0
	case 0x113:
		pollDiag()
		updateTray()
		if ses != nil {
			tickAI(ses.current())
		}
		if ses != nil && events.active {
			eventTick(ses.current())
		}
		select {
		case upd := <-reports:
			if upd.origin == ses && ses != nil && ses.current() != nil {
				status = upd.status
				info = "Lettura completata"
				if status.Battery == "" && status.Labels == [4]string{} {
					info = "Nessun valore disponibile"
				}
			}
		default:
		}
		if ses != nil {
			if f := ses.current(); f != nil {
				if !priorStamp.IsZero() {
					maxGap = max(maxGap, f.stamp.Sub(priorStamp).Milliseconds())
				}
				priorStamp = f.stamp
			} else {
				status = state{}
			}
		}
		if !status.When.IsZero() && time.Since(status.When) > 60*time.Second {
			status = state{}
		}

		if ses != nil && ses.current() == nil {
			remote = false
		}
		if ses != nil && time.Since(lastCheck) >= time.Second {
			n := ses.count.Load()
			fps = float64(n-previous) / time.Since(lastCheck).Seconds()
			previous = n
			lastCheck = time.Now()
		}
		if rec != nil {
			select {
			case <-rec.done:
				rec = nil
			default:
			}
		}
		select {
		case info = <-notices:
			us("InvalidateRect", h, 0, 0)
		default:
		}
		if ses != nil && us("IsIconic", h) == 0 && us("IsWindowVisible", h) != 0 {
			us("InvalidateRect", h, 0, 0)
		}
		return 0
	case 2:
		if tray.Icon != 0 {
			notify(2)
			us("DestroyIcon", tray.Icon)
		}
		disconnect()
		us("PostQuitMessage", 0)
		return 0
	}
	return us("DefWindowProcW", h, m, w, l)
}
func main() {
	runtime.LockOSThread()
	home, e := os.UserHomeDir()
	folder = filepath.Join(home, "Termolume")
	initLogo()
	loadPrefs()
	if e == nil {
		e = os.MkdirAll(folder, 0700)
	}
	if e == nil {
		e = prepare()
	}
	if e != nil {
		us("MessageBoxW", 0, ws(e.Error()), ws("Avvio Termolume"), 16)
		return
	}
	c := wc{style: 11, fn: syscall.NewCallback(wnd), instance: call(syscall.NewLazyDLL("kernel32.dll"), "GetModuleHandleW", 0), cursor: us("LoadCursorW", 0, 32512), name: ws("OT04Window")}
	if us("RegisterClassW", ptr(&c)) == 0 {
		return
	}
	hwnd = us("CreateWindowExW", 0, c.name, ws("Termolume   /   0.13 beta     ·     Giulio Nicolai"), 0xcf0000, 0x80000000, 0, 1100, 735, 0, 0, c.instance, 0)
	if hwnd == 0 {
		return
	}
	initTray(c.instance)
	us("ShowWindow", hwnd, 1)
	us("SetTimer", hwnd, 1, 16, 0)
	if len(os.Args) == 2 {
		openMedia(os.Args[1])
	} else if prefs.AutoLive {
		action(1)
	}
	var msg message
	for int32(us("GetMessageW", ptr(&msg), 0, 0, 0)) > 0 {
		us("TranslateMessage", ptr(&msg))
		us("DispatchMessageW", ptr(&msg))
	}
	workers.Wait()
}
