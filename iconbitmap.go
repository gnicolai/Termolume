//go:build ignore

// SPDX-License-Identifier: GPL-3.0-only
// Produce a Win32 32-bit icon DIB from the existing brand asset.
package main

import (
	"encoding/binary"
	"image/png"
	"os"
)

func main() {
	f, e := os.Open("logo.png")
	if e != nil {
		panic(e)
	}
	img, e := png.Decode(f)
	if e != nil {
		panic(e)
	}
	if img.Bounds().Dx() != 128 || img.Bounds().Dy() != 128 {
		panic("expected 128x128")
	}
	buf := make([]byte, 40+128*128*4+128*16)
	for i, v := range []uint32{40, 128, 256, 32<<16 | 1, 0, 128 * 128 * 4} {
		binary.LittleEndian.PutUint32(buf[i*4:], v)
	}
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			p := 40 + ((127-y)*128+x)*4
			buf[p], buf[p+1], buf[p+2], buf[p+3] = byte(b>>8), byte(g>>8), byte(r>>8), byte(a>>8)
		}
	}
	if _, e = os.Stdout.Write(buf); e != nil {
		panic(e)
	}
}
