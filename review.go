// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var categories = []string{"car", "cat", "dog", "person", "wild_boar", "red_deer", "roe_deer", "fox", "hare", "wolf", "badger", "fallow_deer", "animal", "vehicle"}
var poses = []string{"unspecified", "side", "front", "rear", "above"}

type annotation struct {
	Class                    int
	Left, Top, Right, Bottom float64
	View                     string
}
type sampleData struct {
	Version       string
	Source        string
	Detector      string
	Threshold     int
	Width, Height int
	Labels        []string
	Predictions   []detection
	Reviewed      []annotation
}
type reviewState struct {
	frame *frame
	data  sampleData
	sel   int
	undo  [][]annotation
}

func freezeReview(f *frame, o *overlay, mode, src string, limit int) *reviewState {
	r := &reviewState{frame: f, sel: -1, data: sampleData{"0.13", src, mode, limit, f.w, f.h, categories, []detection{}, []annotation{}}}
	if o.visible(f) {
		for _, t := range o.tracks {
			d := t.detection
			if mode == "MDV6" {
				if d.C < 0 || d.C > 2 {
					continue
				}
				d.C = [3]int{12, 3, 13}[d.C]
			} else if mode == "BAMBI" {
				d.C += 4
			}
			r.data.Predictions = append(r.data.Predictions, d)
			r.data.Reviewed = append(r.data.Reviewed, annotation{d.C, d.L, d.T, d.R, d.B, poses[0]})
		}
	}
	if len(r.data.Reviewed) > 0 {
		r.sel = 0
	}
	return r
}
func (r *reviewState) remember() {
	r.undo = append(r.undo, slices.Clone(r.data.Reviewed))
	if len(r.undo) > 64 {
		r.undo = r.undo[1:]
	}
}
func (r *reviewState) back() {
	if n := len(r.undo); n > 0 {
		r.data.Reviewed = r.undo[n-1]
		r.undo = r.undo[:n-1]
		r.sel = len(r.data.Reviewed) - 1
	}
}
func (r *reviewState) remove() {
	if r.sel < 0 {
		return
	}
	r.remember()
	r.data.Reviewed = slices.Delete(r.data.Reviewed, r.sel, r.sel+1)
	r.sel = min(r.sel, len(r.data.Reviewed)-1)
}
func (r *reviewState) add(x, y, u, v float64) {
	r.remember()
	r.sel = len(r.data.Reviewed)
	r.data.Reviewed = append(r.data.Reviewed, annotation{-1, min(x, u), min(y, v), max(x, u), max(y, v), poses[0]})
}
func (r *reviewState) yolo() (string, error) {
	var s strings.Builder
	for _, a := range r.data.Reviewed {
		if !(a.Class >= 0 && a.Class < len(categories) && a.Left >= 0 && a.Top >= 0 && a.Right <= 1 && a.Bottom <= 1 && a.Left < a.Right && a.Top < a.Bottom) {
			return "", fmt.Errorf("invalid annotation")
		}
		fmt.Fprintf(&s, "%d %.8f %.8f %.8f %.8f\n", a.Class, (a.Left+a.Right)/2, (a.Top+a.Bottom)/2, a.Right-a.Left, a.Bottom-a.Top)
	}
	return s.String(), nil
}
func reviewDir() string { return filepath.Join(folder, "Dataset") }
func (r *reviewState) save() (string, error) {
	txt, e := r.yolo()
	if e != nil {
		return "", e
	}
	dir := reviewDir()
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	tmp, e := os.CreateTemp(dir, ".sample-*")
	if e != nil {
		return "", e
	}
	defer func() { tmp.Close(); os.Remove(tmp.Name()) }()
	id := "TL-" + time.Now().Format("20060102-150405") + "-" + strings.TrimPrefix(filepath.Base(tmp.Name()), ".sample-")
	z := zip.NewWriter(tmp)
	f := r.frame
	img := image.NewRGBA(image.Rect(0, 0, f.w, f.h))
	for y := 0; y < f.h; y++ {
		for x := 0; x < f.w; x++ {
			p := (f.h-1-y)*f.stride + x*3
			j := y*img.Stride + x*4
			img.Pix[j], img.Pix[j+1], img.Pix[j+2], img.Pix[j+3] = f.pix[p+2], f.pix[p+1], f.pix[p], 255
		}
	}
	out, e := z.CreateHeader(&zip.FileHeader{Name: "images/" + id + ".png", Method: zip.Store})
	if e != nil {
		return "", e
	}
	if e = png.Encode(out, img); e != nil {
		return "", e
	}
	meta, e := json.MarshalIndent(r.data, "", "  ")
	if e != nil {
		return "", e
	}
	for name, content := range map[string]string{"labels/" + id + ".txt": txt, "reviews/" + id + ".json": string(meta), "classes.txt": strings.Join(categories, "\n") + "\n"} {
		w, e := z.Create(name)
		if e != nil {
			return "", e
		}
		if _, e = w.Write([]byte(content)); e != nil {
			return "", e
		}
	}
	if e = z.Close(); e != nil {
		return "", e
	}
	if e = tmp.Close(); e != nil {
		return "", e
	}
	path := filepath.Join(dir, id+".zip")
	return path, os.Rename(tmp.Name(), path)
}
