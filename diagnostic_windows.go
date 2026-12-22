// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
)

var busyDiag bool

type finishedDiag struct {
	species bool
	owner   *reviewState
	path    string
	result  diagnosticResult
	roi     *annotation
}

var diagDone = make(chan finishedDiag, 1)
var plot *finishedDiag
var plotID int

func startDiag() {
	if busyDiag || review == nil {
		return
	}
	exe, _ := os.Executable()
	dir := filepath.Join(filepath.Dir(exe), "ai")
	py := filepath.Join(dir, "venv", "Scripts", "python.exe")
	for _, p := range []string{py, filepath.Join(dir, "mdv6-yolov10c_640_fp16.tflite"), filepath.Join(dir, "mdv6-yolov10c_320_fp16.tflite"), filepath.Join(dir, "ground.py")} {
		if _, e := os.Stat(p); e != nil {
			reviewMsg = lang("Esegui prima Setup-Ground.cmd.", "Run Setup-Ground.cmd first.")
			return
		}
	}
	f := review.frame
	en := prefs.English
	var roi *annotation
	if review.sel >= 0 {
		a := review.data.Reviewed[review.sel]
		roi = &a
	}
	busyDiag = true
	reviewMsg = lang("Test MDV6 in corso. Il report si aprirà in Blocco note.", "MDV6 test in progress. Report will open in Notepad.")
	workers.Add(1)
	job := finishedDiag{owner: review, roi: roi}
	plot = nil
	go func() {
		defer workers.Done()
		job.path, _ = runEngine(py, dir, f, roi, en, &job.result, "MDV6", true)
		diagDone <- job
	}()
}
func pollDiag() {
	select {
	case job := <-diagDone:
		path := job.path
		if job.owner == review && path != "" && !job.species {
			plot = &job
			plotID = 0
		}
		busyDiag = false
		msg := lang("Test fallito. Consulta Termolume / MDV6-error.log.", "Test failed. See Termolume / MDV6-error.log.")
		if job.species {
			msg = lang("Errore SpeciesNet. Controlla SpeciesNet-error.log e la cartella dei report.", "SpeciesNet error. Check SpeciesNet-error.log and the output folder.")
		}
		if path != "" {
			msg = lang("Report in Termolume / ", "Report in Termolume / ") + filepath.Base(path)
			exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "notepad.exe"), path).Start()
		}
		if review != nil {
			reviewMsg = msg
		} else {
			info = msg
		}
		us("InvalidateRect", hwnd, 0, 0)
	default:
	}
}
func drawPlot(w, h int) {
	m := plot.result.Maps[plotID]
	if a := plot.roi; a != nil {
		lineBox(boxX+int(a.Left*float64(boxW)), boxY+int(a.Top*float64(boxH)), int((a.Right-a.Left)*float64(boxW)), int((a.Bottom-a.Top)*float64(boxH)), white)
	}
	for i := len(m.Boxes) - 1; i >= 0; i-- {
		b := m.Boxes[i]
		if b.C < 0 || b.C > 2 {
			continue
		}
		x, y := boxX+int(b.L*float64(boxW)), boxY+int(b.T*float64(boxH))
		col := gold
		if b.Inside {
			col = 0x70d7ff
		}
		lineBox(x, y, max(3, int(math.Round((b.R-b.L)*float64(boxW)))), max(3, int(math.Round((b.B-b.T)*float64(boxH)))), col)
		if i < 6 {
			xx, yy := min(x, boxX+boxW-117), max(boxY, y-18)
			fill(xx, yy, 117, 18, bg)
			cls := 4 + b.C
			if m.Ground {
				cls = [3]int{12, 3, 13}[b.C]
			}
			label(xx, yy, 117, 18, fmt.Sprintf("%s %.1f%%", className(cls), b.S*100), 12, col, true)
		}
	}
	btn(240, 18, h-128, 46, 29, "‹", box, true)
	btn(241, 70, h-128, 46, 29, "›", box, true)
	label(124, h-128, w-555, 29, fmt.Sprintf("%d/%d   %s    ·   %d box", plotID+1, len(plot.result.Maps), m.Title, len(m.Boxes)), 14, white, false)
	btn(242, w-427, h-128, 105, 29, lang("Chiudi test", "Close test"), box, true)
	label(18, h-98, w-320, 24, lang("Proposte diagnostiche, escluse dal dataset. Bianco = riferimento.", "Diagnostic boxes are excluded from the dataset. White = reference."), 13, muted, false)
}

func startSpecies() {
	if busyDiag || review == nil || review.sel < 0 {
		return
	}
	exe, _ := os.Executable()
	dir := filepath.Join(filepath.Dir(exe), "ai")
	py := filepath.Join(dir, "venv", "Scripts", "python.exe")
	for _, p := range []string{py, filepath.Join(dir, "species.py"), filepath.Join(dir, "model.onnx"), filepath.Join(dir, "labelmap.txt")} {
		if _, err := os.Stat(p); err != nil {
			reviewMsg = lang("Esegui Setup-Species.cmd per installare il test opzionale.", "Run Setup-Species.cmd to install the optional test.")
			return
		}
	}
	f, a, en := review.frame, review.data.Reviewed[review.sel], prefs.English
	if (a.Right-a.Left)*float64(f.w) < 5 || (a.Bottom-a.Top)*float64(f.h) < 5 {
		reviewMsg = lang("Selezione troppo piccola", "Selection too small")
		return
	}
	busyDiag = true
	reviewMsg = lang("SpeciesNet · analisi sperimentale di due ritagli…", "SpeciesNet · testing two crops…")
	job := finishedDiag{owner: review, species: true}
	workers.Add(1)
	go func() { defer workers.Done(); job.path, _ = speciesReport(py, dir, f, a, en); diagDone <- job }()
}
