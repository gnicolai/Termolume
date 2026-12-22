// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var inverse bool

func aiStatus() string {
	if model == nil {
		return "AI OFF"
	}
	if model.failed.Load() {
		return lang("Errore AI · vedi AI.log", "AI error · see AI.log")
	}
	if !model.ready.Load() {
		return lang("Caricamento…", "Loading…")
	}
	if r := model.last.Load(); r != nil {
		if time.Since(r.stamp) > time.Second {
			return lang("AI in ritardo", "AI delayed")
		}
		if wildlife {
			return fmt.Sprintf("MDV6 · CPU · %d ms", r.ms)
		}
		return fmt.Sprintf("LiteRT · CPU · %d ms", r.ms)
	}
	return lang("In attesa di video", "Waiting for video")
}
func aiPanel(x int, live bool) {
	label(x, 119, 244, 26, aiStatus(), 14, gold, false)
	text := lang("Attiva AI", "Start AI")
	if model != nil {
		text = lang("Ferma AI", "Stop AI")
	}
	btn(101, x, 148, 244, 33, text, selected(model != nil), live || model != nil)
	label(x, 188, 244, 26, lang("SOGLIA DI RILEVAMENTO", "DETECTION THRESHOLD"), 12, muted, false)
	for i, n := range []int{25, 45, 65, 80} {
		btn(102+i, x+62*i, 216, 58, 30, fmt.Sprint(n, "%"), selected(threshold == n), true)
	}
	for i, on := range enabled {
		if wildlife && i == 3 {
			continue
		}
		btn(106+i, x+i%2*124, 262+38*(i/2), 120, 33, category(i, prefs.English), selected(on), true)
	}
	if wildlife {
		status := "OFF"
		if liveNet != nil {
			status = "..."
			if liveNet.ready.Load() {
				status = "ON"
			}
			if liveNet.failed.Load() {
				status = "ERR"
			}
		}
		btn(116, x+124, 300, 120, 33, lang("Specie ", "Species ")+status, selected(liveNet != nil), true)
	}
	t := lang("Ingresso · Bianco caldo", "Input · White hot")
	if inverse {
		t = lang("Ingresso · Nero caldo", "Input · Black hot")
	}
	btn(110, x, 350, 244, 33, t, box, true)
	if wildlife {
		btn(114, x, 389, 72, 30, "Fast 320", selected(wildlifeFast), model == nil)
		btn(115, x+76, 389, 86, 30, "Quality 640", selected(!wildlifeFast && !adaptive), model == nil)
		btn(117, x+166, 389, 78, 30, "Adaptive", selected(adaptive), model == nil)
	} else {
		label(x, 386, 244, 26, lang("Abbina alla palette del visore", "Match the camera palette"), 13, muted, false)
	}
	btn(111, x, 426, 244, 35, lang("Clip su rilevamento AI", "AI event clips")+[]string{" OFF", " ON"}[boolInt(aiClips)], selected(aiClips), aiClips || live && model != nil && model.ready.Load() && !model.failed.Load())
	hint := lang("2 rilevamenti consecutivi", "2 consecutive detections")
	if liveNet != nil {
		hint = lang("? = ipotesi SpeciesNet", "? = SpeciesNet guess")
		if liveNet.failed.Load() {
			hint = "Species-live.log"
		}
	}
	if wildlife && !(liveNet != nil && liveNet.failed.Load()) {
		region := []string{lang("Mondo", "World"), lang("Europa", "Europe"), lang("Nord America", "North America")}[prefs.Region]
		btn(118, x, 465, 244, 28, lang("Area · ", "Region · ")+region, box, true)
	} else {
		label(x, 466, 244, 23, hint, 13, muted, false)
	}
	btn(112, x, 497, 118, 32, "Standard", selected(!wildlife), model == nil)
	btn(113, x+124, 497, 120, 32, "MegaDetector", selected(wildlife), model == nil)
	label(x, 532, 244, 22, lang("Ferma AI per cambiare modello", "Stop AI to switch models"), 12, muted, false)
}
func aiAction(id int, f *frame) {
	editing = false
	switch {
	case id == 100:
		tab = 4
		return
	case id == 112 || id == 113:
		if model == nil && wildlife != (id == 113) {
			wildlife = id == 113
			enabled = [4]bool{true, true, true, true}
			serial = 0
		}
	case id == 118 && wildlife:
		prefs.Region = (prefs.Region + 1) % 3
		savePrefs()
		if liveNet != nil {
			liveNet.cache = map[int]guess{}
			liveNet.history = nil
		}
	case id == 114 || id == 115 || id == 117:
		if model == nil && wildlife {
			wildlifeFast = id == 114
			adaptive = id == 117
		}
	case id == 116 && wildlife:
		if liveNet != nil {
			stopSpecies()
			speciesOptOut = true
			marks.Store(nil)
			return
		}
		exe, _ := os.Executable()
		dir := filepath.Join(filepath.Dir(exe), "ai")
		if !installed(dir) {
			us("MessageBoxW", hwnd, ws(lang("Chiudi Termolume, esegui Setup-Species.cmd e riapri MegaDetector.", "Close Termolume, run Setup-Species.cmd and restart MegaDetector.")), ws("SpeciesNet"), 0x40)
			return
		}
		speciesOptOut = false
		if model != nil {
			startSpeciesLive(filepath.Join(dir, "venv", "Scripts", "python.exe"), dir)
		} else {
			us("MessageBoxW", hwnd, ws(lang("Specie si avvia con Attiva AI.", "Species will start with Start AI.")), ws("SpeciesNet"), 0x40)
		}
		return
	case id == 101:
		if model != nil {
			stopAI()
			return
		}
		if ses == nil || f == nil {
			return
		}
		exe, _ := os.Executable()
		dir := filepath.Join(filepath.Dir(exe), "ai")
		py := filepath.Join(dir, "venv", "Scripts", "python.exe")
		script := filepath.Join(dir, "detect.py")
		weights := filepath.Join(dir, "detect.tflite")
		if wildlife {
			py = filepath.Join(dir, "venv", "Scripts", "python.exe")
			script = filepath.Join(dir, "ground.py")
			weights = filepath.Join(dir, "mdv6-yolov10c_640_fp16.tflite")
			if wildlifeFast {
				weights = filepath.Join(dir, "mdv6-yolov10c_320_fp16.tflite")
			}
		}
		files := []string{py, script, weights}
		if wildlife && adaptive {
			files = append(files, filepath.Join(dir, "mdv6-yolov10c_320_fp16.tflite"))
		}
		for _, file := range files {
			if _, err := os.Stat(file); err != nil {
				if wildlife {
					us("MessageBoxW", hwnd, ws(lang("Esegui Setup-Ground.cmd con Internet disponibile.", "Run Setup-Ground.cmd while online.")), ws("MDV6"), 0x40)
					return
				}
				us("MessageBoxW", hwnd, ws(lang("Chiudi Termolume ed esegui Setup-AI.cmd dalla cartella estratta con Internet disponibile.", "Close Termolume and run Setup-AI.cmd from the extracted folder while online.")), ws("Termolume AI"), 0x40)
				return
			}
		}
		model = beginAI(ses, py, script, inverse)
		if wildlife && !speciesOptOut && installed(dir) {
			startSpeciesLive(py, dir)
		}
	case id >= 102 && id <= 105:
		threshold = []int{25, 45, 65, 80}[id-102]
	case id >= 106 && id <= 109:
		enabled[id-106] = !enabled[id-106]
	case id == 110:
		inverse = !inverse
		if model != nil {
			model.invert.Store(inverse)
			model.last.Store(nil)
		}
	case id == 111:
		if aiClips {
			stopEvents()
			aiClips = false
		} else if model != nil && f != nil {
			stopEvents()
			aiClips = true
			events = motionState{active: true}
			clips.reset(15)
		}
	}
	clearAI()
}
func tickAI(f *frame) {
	triggered = false
	if model == nil || model.failed.Load() || f == nil {
		marks.Store(nil)
	}
	if model == nil {
		return
	}
	if model.failed.Load() {
		if aiClips {
			stopEvents()
			aiClips = false
		}
		return
	}
	if f == nil {
		clearAI()
		model.last.Store(nil)
		return
	}
	trackFrame(model.last.Load(), prefs.English)
	updateSpecies(model.source.Load(), inverse, prefs.English)
	if aiClips {
		triggered = chooseAI(model.last.Load(), time.Now())
	}
}
func drawAI(x, y, w, h int, f *frame) {
	if f == nil || model == nil || model.failed.Load() {
		return
	}
	r := marks.Load()
	if !r.visible(f) {
		return
	}
	k := math.Min(float64(w)/float64(f.w), float64(h)/float64(f.h))
	a, b := int(float64(f.w)*k), int(float64(f.h)*k)
	x += (w - a) / 2
	y += (h - b) / 2
	for _, d := range r.tracks {
		if !d.usable() {
			continue
		}
		l, t := x+int(d.L*float64(a)), y+int(d.T*float64(b))
		right, bottom := x+int(d.R*float64(a)), y+int(d.B*float64(b))
		c := d.color
		if prefs.Night {
			c = white
		}
		fill(l, t, right-l, 2, c)
		fill(l, bottom-2, right-l, 2, c)
		fill(l, t, 2, bottom-t, c)
		fill(right-2, t, 2, bottom-t, c)
		lines := strings.Split(d.text, "\n")
		ty := max(y, t-21*len(lines))
		width := min(a, max(126, len(lines[0])*8+12))
		tx := min(l, x+a-width)
		for j, line := range lines {
			size, ink := 14, c
			if j > 0 {
				size = 12
				ink = muted
			}
			fill(tx, ty+21*j, width, 21, bg)
			label(tx, ty+21*j, width, 21, line, size, ink, true)
		}
	}
}
