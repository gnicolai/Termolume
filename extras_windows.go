// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

//go:embed logo.png
var logoData []byte
var logo *frame

func initLogo() {
	img, e := png.Decode(bytes.NewReader(logoData))
	if e != nil {
		return
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	s := (3*w + 3) &^ 3
	logo = &frame{w, h, s, make([]byte, s*h), time.Now()}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			i := (h-1-y)*s + x*3
			logo.pix[i] = byte(b >> 8)
			logo.pix[i+1] = byte(g >> 8)
			logo.pix[i+2] = byte(r >> 8)
		}
	}
}

var dictionary = map[string]string{
	"Collega il PC al Wi-Fi del visore, poi premi Connetti.": "Join the monocular Wi-Fi and press Connect.",
	"Avvio del motore video fallito":                         "Video engine failed to start", "Avvio registrazione fallito": "Recording failed to start", "Errore MP4. Verifica spazio e cartella": "MP4 error. Check disk space and folder", "Segnale perso. Clip chiusa, riavvia REC": "Signal lost. Clip closed. Restart REC", "MP4 salvato in Termolume": "MP4 saved in Termolume", "Attendi la risposta del visore": "Waiting for device", "Nessuna risposta dal visore": "No device response", "Errore profilo": "Profile write error", "Errore replay": "Replay failed", "Replay salvato": "Replay saved",
	"In attesa del visore": "Waiting for device", "Wi-Fi diretto    /    RTSP su TCP": "Direct Wi-Fi    /    RTSP over TCP", "Connessione in corso": "Connecting", "DISCONNESSO": "OFFLINE", "CONNESSIONE": "CONNECTING", "IN DIRETTA": "LIVE", "Connetti": "Connect", "Disconnetti": "Disconnect", "Foto PNG": "PNG snapshot", "Registra MP4": "Record MP4", "Schermo intero  F11": "Fullscreen  F11", "Salvataggio MP4 in corso...": "Saving MP4...", "Disconnesso": "Disconnected", "Riconnessione automatica attiva. F11 per lo schermo intero.": "Auto reconnect enabled. F11 for fullscreen.", "Errore di salvataggio PNG": "PNG save failed", "PNG salvato in Termolume": "PNG saved in Termolume", "Registrazione locale a 25 fps, senza audio": "Recording locally at 25 fps without audio", "Invio al visore...": "Sending to device...", "Invia": "Send", "Luminosità": "Brightness", "Contrasto": "Contrast", "Bianco caldo": "White hot", "Nero caldo": "Black hot", "Rosso caldo": "Red hot", "Ferro": "Iron", "Blu caldo": "Blue hot", "Verde caldo": "Green hot",
	"Visore": "Device", "Studio": "Studio", "Archivio": "Gallery", "Attiva comandi": "Enable controls", "Blocca comandi": "Disable controls", "Aggiorna dati": "Read device", "Confronta": "Compare", "Chiudi confronto": "Close comparison", "Salva": "Save", "Carica": "Load", "Apri cartella": "Open folder", "Aggiorna": "Refresh", "Riduzione rumore": "Denoise", "Spento": "Off", "Salva replay": "Save replay", "Profilo salvato": "Profile saved", "Profilo caricato sul PC": "Profile loaded locally", "Leggera": "Light", "Forte": "Strong", "Esporta report": "Save report", "Report salvato": "Report saved", "Archivio vuoto": "Empty gallery", "n.d.": "n/a", "Errore report": "Report failed", "Lettura completata": "Read completed", "Nessun valore disponibile": "No values available"}

func tr(s string) string {
	if prefs.English && dictionary[s] != "" {
		return dictionary[s]
	}
	return s
}
func lang(it, en string) string {
	if prefs.English {
		return en
	}
	return it
}

var tab, noise, slot, window, page int
var files []string
var compare [6]*frame
var status state
var seen *frame
var clean *frame
var lastNoise int
var maxGap int64
var priorStamp time.Time

func view(f *frame) *frame {
	if f != seen || noise != lastNoise {
		seen = f
		clean = process(f, noise, -1)
		lastNoise = noise
	}
	return clean
}
func render(x, y, w, h int, f *frame) {
	if compare[0] == nil {
		picture(x, y, w, h, view(f))
		drawAI(x, y, w, h, f)
		return
	}
	for i, m := range compare {
		a, b := w/2, h/3
		xx, yy := x+i%2*a, y+i/2*b
		picture(xx, yy, a-2, b-2, m)
		fill(xx, yy, 120, 21, bg)
		label(xx, yy, 120, 21, controls[0].labels[i], 13, white, true)
	}
}
func swatch(x, y, w, h, p int) {
	for i := 0; i < w; i++ {
		fill(x+i, y, 1, h, tone(p, i*255/(w-1)))
	}
}
func selected(v bool) int {
	if v {
		return mint
	}
	return box
}
func tabs(x, h int, live bool) {
	for i, t := range []string{"Visore", "Studio", "Archivio"} {
		btn(50+i, x+83*i, 78, 79, 31, t, selected(i == tab), true)
	}
	switch tab {
	case 4:
		aiPanel(x, live)
	case 3:
		settings(x, live)
	case 0:
		label(x, 115, 244, 26, "BUFFER   /   ms", 12, muted, false)
		for i, n := range []int{0, 50, 100, 250} {
			btn(10+i, x+62*i, 144, 58, 27, fmt.Sprint(n), selected(n == delay), true)
		}
		if localView() {
			label(x, 190, 244, 25, lang("File locale · comandi disattivati", "Local file · controls disabled"), 15, gold, false)
			break
		}
		if target() != guideIP {
			label(x, 190, 244, 25, lang("Solo video RTSP", "RTSP video only"), 15, gold, false)
			break
		}
		btn(20, x, 181, 125, 32, []string{"Attiva comandi", "Blocca comandi"}[boolInt(remote)], box, live || remote)
		btn(53, x+130, 181, 114, 32, "Aggiorna dati", box, live && !reading.Load())
		for i, k := range controls {
			y := 220 + i*70
			label(x, y, 104, 24, k.name, 14, white, false)
			actual := status.Labels[i]
			if actual == "" {
				actual = "n.d."
			}
			label(x+101, y, 143, 24, lang("Letto  ", "Read  ")+tr(actual), 13, muted, true)
			btn(30+3*i, x, y+25, 31, 31, "−", box, true)
			label(x+32, y+25, 106, 31, k.labels[values[i]], 14, white, true)
			btn(31+3*i, x+139, y+25, 31, 31, "+", box, true)
			btn(32+3*i, x+176, y+25, 68, 31, "Invia", box, live && remote && !apiBusy.Load())
			if i == 0 {
				swatch(x+33, y+54, 103, 4, values[0])
			}
		}
		battery := status.Battery
		if battery == "" {
			battery = tr("n.d.")
		}
		label(x, 503, 244, 26, lang("Batteria   ", "Battery   ")+battery, 14, gold, false)
		label(x, 530, 244, 23, lang("Solo Invia modifica il visore", "Only Send changes the device"), 13, muted, false)
	case 1:
		label(x, 119, 244, 26, lang("REPLAY  /  secondi", "REPLAY  /  seconds"), 12, muted, false)
		for i, n := range []int{0, 30, 60, 120} {
			btn(60+i, x+i*62, 148, 58, 30, []string{"Off", "30", "60", "120"}[i], selected(n == window), true)
		}
		sec := history.seconds()
		btn(64, x, 184, 244, 32, fmt.Sprintf("%s   ·   %d s", tr("Salva replay"), sec), box, sec > 0 && !exporting.Load())
		label(x, 226, 244, 27, "Riduzione rumore", 14, muted, false)
		for i, t := range []string{"Spento", "Leggera", "Forte"} {
			btn(65+i, x+83*i, 257, 79, 30, t, selected(i == noise), true)
		}
		btn(68, x, 300, 244, 33, []string{"Confronta", "Chiudi confronto"}[boolInt(compare[0] != nil)], box, live || compare[0] != nil)
		label(x, 336, 244, 24, lang("Simulazione locale su fermo immagine", "Local simulation on a still frame"), 13, muted, false)
		label(x, 370, 244, 23, lang("PROFILI LOCALI", "LOCAL PROFILES"), 12, muted, false)
		for i := 0; i < 3; i++ {
			t := fmt.Sprintf("%02d", i+1)
			if valid(prefs.Presets[i]) {
				t += "  •"
			}
			btn(70+i, x+83*i, 397, 79, 30, t, selected(i == slot), true)
		}
		btn(73, x, 434, 118, 30, "Salva", box, true)
		btn(74, x+125, 434, 119, 30, "Carica", box, valid(prefs.Presets[slot]))
		label(x, 477, 244, 24, fmt.Sprintf("Max Δ   %d ms", maxGap), 14, white, false)
		n := int32(0)
		if ses != nil {
			n = max(0, ses.attempt.Load()-1)
		}
		label(x, 504, 244, 24, fmt.Sprintf(lang("Nuovi tentativi   %d", "Retries   %d"), n), 14, muted, false)
	case 2:
		btn(80, x, 122, 117, 30, "Aggiorna", box, true)
		btn(5, x+123, 122, 121, 30, "Apri cartella", box, true)
		if len(files) == 0 {
			label(x, 170, 244, 24, "Archivio vuoto", 14, muted, true)
		}
		for i := 0; i < 8 && page*8+i < len(files); i++ {
			btn(81+i, x, 164+i*41, 244, 36, files[page*8+i][7:], box, true)
		}
		btn(89, x, 501, 53, 30, "‹", box, page > 0)
		btn(90, x+191, 501, 53, 30, "›", box, (page+1)*8 < len(files))
		label(x+54, 501, 135, 30, fmt.Sprintf("%d / %d", page+1, max(1, (len(files)+7)/8)), 14, muted, true)
	}
	if tab == 4 {
		btn(120, x, h-94, 244, 38, lang("Correggi riconoscimento  ·  C", "Review detections  ·  C"), mint, live && compare[0] == nil)
	} else {
		btn(54, x, h-94, 244, 38, "Esporta report", box, true)
	}
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
func extra(id int, f *frame) {
	switch id {
	case 49:
		prefs.English = !prefs.English
		savePrefs()
	case 50, 51, 52:
		tab = id - 50
		if tab == 2 {
			files = gallery()
			page = 0
		}
	case 53:
		if f != nil {
			refresh(ses)
		}
	case 54:
		a := int32(0)
		if ses != nil {
			a = ses.attempt.Load()
		}
		w, h := 0, 0
		if f != nil {
			w = f.w
			h = f.h
		}
		report := fmt.Sprintf("Termolume 0.13 beta / win-x64\nVideo %dx%d / %.1f decoded fps\nBuffer %d ms / max sampled frame gap %d ms / attempts %d\nBattery returned %t / readback %v\n", w, h, fps, delay, maxGap, a, status.Battery != "", status.Labels)
		if os.WriteFile(filename("-report.txt"), []byte(report), 0600) == nil {
			info = "Report salvato"
		} else {
			info = "Errore report"
		}
	case 60, 61, 62, 63:
		window = []int{0, 30, 60, 120}[id-60]
		history.reset(window)
	case 64:
		exportHistory()
	case 65, 66, 67:
		noise = id - 65
	case 68:
		if compare[0] != nil {
			compare = [6]*frame{}
		} else if f != nil {
			for i := range compare {
				compare[i] = process(view(f), 0, i)
			}
		}
	case 70, 71, 72:
		slot = id - 70
	case 73:
		prefs.Presets[slot] = &profile{values, delay, noise}
		savePrefs()
		info = "Profilo salvato"
	case 74:
		if p := prefs.Presets[slot]; valid(p) {
			values = p.Levels
			delay = p.Delay
			noise = p.Noise
			info = "Profilo caricato sul PC"
		}
	case 80:
		files = gallery()
		page = 0
	case 89:
		if page > 0 {
			page--
		}
	case 90:
		if (page+1)*8 < len(files) {
			page++
		}
	default:
		if id >= 81 && id <= 88 {
			j := page*8 + id - 81
			if j < len(files) {
				p := filepath.Join(folder, files[j])
				if _, e := os.Stat(p); e == nil {
					exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), p).Start()
				}
			}
		}
	}
}
