// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

//go:embed diagnostic.py
var diagScript string

type diagBox struct {
	detection
	Inside bool
	IoU    float64
}
type diagMap struct {
	Ground bool
	Title  string
	Boxes  []diagBox
}
type diagnosticResult struct {
	Text string
	Maps []diagMap
}

func runEngine(py, dir string, f *frame, roi *annotation, en bool, result *diagnosticResult, engine string, save bool) (string, error) {
	args := []string{"-I", "-c", diagScript, dir, "it", engine}
	if en {
		args[4] = "en"
	}
	if roi != nil {
		for _, v := range []float64{roi.Left, roi.Top, roi.Right, roi.Bottom} {
			args = append(args, fmt.Sprint(v))
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, py, args...)
	hide(cmd)
	header := make([]byte, 8)
	binary.LittleEndian.PutUint32(header, uint32(f.w))
	binary.LittleEndian.PutUint32(header[4:], uint32(f.h))
	cmd.Stdin = io.MultiReader(bytes.NewReader(header), bytes.NewReader(f.pix))
	var log bytes.Buffer
	cmd.Stderr = &log
	out, err := cmd.Output()
	if err != nil || json.Unmarshal(out, result) != nil || len(result.Maps) == 0 || result.Text == "" {
		os.WriteFile(filepath.Join(folder, engine+"-error.log"), append(log.Bytes(), []byte(fmt.Sprint(err))...), 0600)
		return "", fmt.Errorf("%s failed", engine)
	}
	if engine == "MDV6" {
		bp := filepath.Join(dir, "fauna", "Scripts", "python.exe")
		if _, e := os.Stat(filepath.Join(dir, "bambi.pt")); e == nil {
			var other diagnosticResult
			if _, err := runEngine(bp, dir, f, roi, en, &other, "BAMBI", false); err == nil {
				result.Text += "\n\n" + other.Text
				result.Maps = append(result.Maps, other.Maps...)
			} else {
				result.Text += "\nBAMBI unavailable / non disponibile. See BAMBI-error.log"
			}
		}
	}
	if !save {
		return "", nil
	}
	path := filepath.Join(folder, engine+"-"+time.Now().Format("20060102-150405")+".txt")
	return path, os.WriteFile(path, []byte("\ufeff"+result.Text), 0600)
}
