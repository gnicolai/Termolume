// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image/png"
	"io"
	"strings"
	"testing"
	"time"
)

func TestReviewExport(t *testing.T) {
	folder = t.TempDir()
	f := &frame{8, 8, 24, bytes.Repeat([]byte{25}, 192), time.Now()}
	o := &overlay{f.stamp, []track{{detection{0, .9, .1, .1, .9, .9}, 1, "Cinghiale", 0xff0000}}}
	r := freezeReview(f, o, "BAMBI", "live", 45)
	if r.data.Reviewed[0].Class != 4 {
		t.Fatal("BAMBI mapping")
	}
	r.remove()
	r.back()
	if r.data.Reviewed[0].Class != 4 {
		t.Fatal("undo")
	}
	r.remove()
	r.add(.75, .75, .25, .25)
	if _, e := r.save(); e == nil {
		t.Fatal("missing class")
	}
	r.data.Reviewed[0].Class = 6
	r.data.Reviewed[0].View = "side"
	path, e := r.save()
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != 4 {
		t.Fatal("zip size")
	}
	for _, entry := range z.File {
		input, e := entry.Open()
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(input)
		input.Close()
		if e != nil {
			t.Fatal(e)
		}
		switch strings.Split(entry.Name, "/")[0] {
		case "images":
			img, e := png.Decode(bytes.NewReader(data))
			if e != nil {
				t.Fatal(e)
			}
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x++ {
					a, b, c, _ := img.At(x, y).RGBA()
					if a != 25*257 || b != a || c != a {
						t.Fatal("overlay leaked")
					}
				}
			}
		case "labels":
			if string(data) != "6 0.50000000 0.50000000 0.50000000 0.50000000\n" {
				t.Fatal(string(data))
			}
		case "reviews":
			var d sampleData
			if json.Unmarshal(data, &d) != nil || d.Reviewed[0].View != "side" || d.Predictions[0].C != 4 {
				t.Fatal("audit")
			}
		case "classes.txt":
			if strings.Split(string(data), "\n")[6] != "roe_deer" {
				t.Fatal("labels")
			}
		default:
			t.Fatal(entry.Name)
		}
	}
}
func TestReviewEmptyAndBounds(t *testing.T) {
	folder = t.TempDir()
	f := &frame{2, 2, 8, make([]byte, 16), time.Now()}
	r := freezeReview(f, nil, "off", "file_or_clipboard", 45)
	if txt, e := r.yolo(); e != nil || txt != "" {
		t.Fatal(txt, e)
	}
	if _, e := r.save(); e != nil {
		t.Fatal(e)
	}
	r.add(-.01, 0, 1, 1)
	r.data.Reviewed[0].Class = 1
	if _, e := r.yolo(); e == nil {
		t.Fatal("out of bounds")
	}
}

func TestGroundLabels(t *testing.T) {
	f := &frame{stamp: time.Now()}
	for i, want := range []string{"animal", "person", "vehicle"} {
		o := &overlay{f.stamp, []track{{detection: detection{C: i}}}}
		r := freezeReview(f, o, "MDV6", "file", 45)
		if categories[r.data.Predictions[0].C] != want || categories[r.data.Reviewed[0].Class] != want {
			t.Fatal(want)
		}
	}
}
