// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
)

var review *reviewState
var dragging bool
var startX, startY, endX, endY int
var boxX, boxY, boxW, boxH int
var reviewMsg string

func beginReview() {
	if ses == nil || compare[0] != nil {
		return
	}
	f := shown
	if f == nil {
		f = ses.current()
	}
	if f == nil {
		return
	}
	mode, src := "off", "live"
	if model != nil {
		mode = "NoxVision"
		if wildlife {
			mode = "MDV6"
		}
	}
	if localView() {
		src = "file_or_clipboard"
	}
	plot = nil
	review = freezeReview(f, marks.Load(), mode, src, threshold)
	reviewMsg = ""
	dragging = false
	editing = false
	if full {
		fullscreen()
	}
}
func className(i int) string {
	if i < 0 {
		return "?"
	}
	return lang([]string{"Auto", "Gatto", "Cane", "Persona", "Cinghiale", "Cervo", "Capriolo", "Volpe", "Lepre", "Lupo", "Tasso", "Daino", "Animale", "Veicolo"}[i], []string{"Car", "Cat", "Dog", "Person", "Wild boar", "Red deer", "Roe deer", "Fox", "Hare", "Wolf", "Badger", "Fallow deer", "Animal", "Vehicle"}[i])
}
func lineBox(x, y, a, b, c int) {
	fill(x, y, a, 2, c)
	fill(x, y+b-2, a, 2, c)
	fill(x, y, 2, b, c)
	fill(x+a-2, y, 2, b, c)
}
func drawReview(w, h int) {
	r := review
	f := r.frame
	fill(0, 0, w, h, bg)
	label(20, 0, w-350, 54, lang("Correggi riconoscimento", "Review detections"), 22, white, false)
	x := w - 276
	btn(200, x, 12, 120, 32, lang("Annulla", "Cancel"), box, true)
	btn(201, x+126, 12, 120, 32, lang("Salva ZIP", "Save ZIP"), mint, true)
	a, b := w-332, h-190
	if a < 1 || b < 1 {
		return
	}
	picture(18, 56, a, b, f)
	scale := math.Min(float64(a)/float64(f.w), float64(b)/float64(f.h))
	boxW = max(1, int(float64(f.w)*scale))
	boxH = max(1, int(float64(f.h)*scale))
	boxX = 18 + (a-boxW)/2
	boxY = 56 + (b-boxH)/2
	for i, v := range r.data.Reviewed {
		left, top := boxX+int(v.Left*float64(boxW)), boxY+int(v.Top*float64(boxH))
		col := white
		if v.Class < 0 {
			col = gold
		}
		if i == r.sel {
			col = mint
		}
		lineBox(left, top, int((v.Right-v.Left)*float64(boxW)), int((v.Bottom-v.Top)*float64(boxH)), col)
		tx, ty := min(left, boxX+boxW-105), max(boxY, top-21)
		fill(tx, ty, 105, 21, bg)
		label(tx, ty, 105, 21, fmt.Sprintf("%d  %s", i+1, className(v.Class)), 13, col, true)
	}
	if dragging {
		lineBox(min(startX, endX), min(startY, endY), max(startX, endX)-min(startX, endX), max(startY, endY)-min(startY, endY), gold)
	}
	fill(x-14, 56, 274, h-112, panel)
	btn(202, x, 68, 46, 32, "‹", box, len(r.data.Reviewed) > 0)
	btn(203, x+200, 68, 46, 32, "›", box, len(r.data.Reviewed) > 0)
	label(x+48, 68, 150, 32, fmt.Sprintf("%d / %d", r.sel+1, len(r.data.Reviewed)), 15, white, true)
	c, pose := -1, ""
	if r.sel >= 0 {
		c = r.data.Reviewed[r.sel].Class
		pose = r.data.Reviewed[r.sel].View
	}
	label(x, 110, 245, 25, lang("CATEGORIA", "CLASS"), 13, muted, false)
	for i := range categories {
		btn(210+i, x+i%2*125, 138+i/2*30, 120, 27, className(i), selected(i == c), r.sel >= 0)
	}
	label(x, 354, 245, 25, lang("VISTA", "VIEW"), 13, muted, false)
	for i, v := range poses {
		t := lang([]string{"Non indicata", "Laterale", "Frontale", "Posteriore", "Dall’alto"}[i], []string{"Unspecified", "Side", "Front", "Rear", "Above"}[i])
		btn(230+i, x+i%2*125, 383+i/2*34, 120, 30, t, selected(v == pose), r.sel >= 0)
	}
	btn(204, x, 498, 120, 33, lang("Elimina", "Delete"), box, r.sel >= 0)
	btn(205, x+125, 498, 120, 33, lang("Indietro", "Undo"), box, len(r.undo) > 0)
	btn(206, x, 545, 245, 32, lang("Apri cartella Dataset", "Open dataset folder"), box, true)
	if plot != nil {
		drawPlot(w, h)
	} else {
		label(18, h-128, w-320, 30, lang("Clic su un riquadro per correggerlo. Trascina per aggiungerne uno.", "Click a box to edit. Drag to add a box."), 14, white, false)
		label(18, h-98, w-320, 30, lang("Elimina i falsi positivi. Controlla tutti i soggetti prima di salvare.", "Delete false positives. Check every subject before saving."), 14, muted, false)
	}
	btn(207, 18, h-69, 150, 29, "Test MDV6", selected(!busyDiag), !busyDiag)
	btn(208, 178, h-69, 138, 29, "SpeciesNet", box, !busyDiag && r.sel >= 0 && plot == nil)
	target := lang("Intero fotogramma", "Whole frame")
	if r.sel >= 0 {
		target = fmt.Sprintf(lang("Riferimento %d", "Reference %d"), r.sel+1)
	}
	if plot != nil {
		target = lang("Azzurro = centro dentro · Oro = fuori", "Blue = center inside · Gold = outside")
	}
	label(324, h-69, w-636, 29, target, 14, muted, false)
	label(18, h-37, w-36, 28, reviewMsg, 14, white, false)
}
func reviewAction(id int) {
	r := review
	if r == nil {
		return
	}
	reviewMsg = ""
	switch {
	case id == 240 || id == 241:
		if plot != nil {
			n := len(plot.result.Maps)
			plotID = (plotID + n + map[int]int{240: -1, 241: 1}[id]) % n
		}
	case id == 242:
		plot = nil
	case id == 208:
		startSpecies()
	case id == 207:
		startDiag()
	case id == 200:
		plot = nil
		review = nil
	case id == 201:
		if _, e := r.yolo(); e != nil {
			reviewMsg = lang("Scegli una categoria per ogni riquadro con il punto interrogativo.", "Choose a class for each box marked with a question mark.")
			return
		}
		if len(r.data.Reviewed) == 0 && us("MessageBoxW", hwnd, ws(lang("Confermi che nessun soggetto delle 12 categorie è presente?", "Confirm that none of the 12 classes is present?")), ws("Dataset"), 0x124) != 6 {
			return
		}
		if _, e := r.save(); e != nil {
			reviewMsg = lang("Errore di salvataggio", "Could not save")
			return
		}
		plot = nil
		review = nil
		info = lang("Correzione salvata in Termolume / Dataset", "Review saved to Termolume / Dataset")
	case id == 202 || id == 203:
		n := len(r.data.Reviewed)
		if n > 0 {
			r.sel = (r.sel + n + map[int]int{202: -1, 203: 1}[id]) % n
		}
	case id == 204:
		r.remove()
	case id == 205:
		r.back()
	case id == 206:
		os.MkdirAll(reviewDir(), 0700)
		exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), reviewDir()).Start()
	case id >= 210 && id < 210+len(categories) && r.sel >= 0:
		r.remember()
		r.data.Reviewed[r.sel].Class = id - 210
	case id >= 230 && id < 230+len(poses) && r.sel >= 0:
		r.remember()
		r.data.Reviewed[r.sel].View = poses[id-230]
	}
}
func reviewInput(h, m, w, l uintptr) bool {
	x, y := int(int16(l)), int(int16(l>>16))
	switch m {
	case 0x100:
		if dragging {
			return true
		}
		if w == 27 {
			reviewAction(200)
		} else if w == 46 {
			reviewAction(204)
		} else if w == 90 && us("GetKeyState", 17)&0x8000 != 0 {
			reviewAction(205)
		}
	case 0x201, 0x203:
		if plot != nil && x >= boxX && x < boxX+boxW && y >= boxY && y < boxY+boxH {
			return true
		}
		if x >= boxX && x < boxX+boxW && y >= boxY && y < boxY+boxH {
			startX, startY, endX, endY = x, y, x, y
			dragging = true
			us("SetCapture", h)
		}
	case 0x200, 0x202:
		if !dragging {
			if m == 0x202 {
				reviewAction(hit(l))
			} else {
				return false
			}
		} else {
			endX = max(boxX, min(boxX+boxW, x))
			endY = max(boxY, min(boxY+boxH, y))
			if m == 0x202 {
				dragging = false
				us("ReleaseCapture")
				u, v := float64(startX-boxX)/float64(boxW), float64(startY-boxY)/float64(boxH)
				if math.Abs(float64(startX-endX)) >= 5 && math.Abs(float64(startY-endY)) >= 5 {
					review.add(u, v, float64(endX-boxX)/float64(boxW), float64(endY-boxY)/float64(boxH))
				} else {
					for i, a := range review.data.Reviewed {
						if u >= a.Left && u <= a.Right && v >= a.Top && v <= a.Bottom {
							review.sel = i
						}
					}
				}
			}
		}
	case 0x215:
		dragging = false
	default:
		return false
	}
	us("InvalidateRect", h, 0, 0)
	return true
}
