// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func speciesReport(py, dir string, f *frame, a annotation, en bool) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	language := "it"
	if en {
		language = "en"
	}
	cmd := exec.CommandContext(ctx, py, "-I", filepath.Join(dir, "species.py"), language, fmt.Sprint(a.Left), fmt.Sprint(a.Top), fmt.Sprint(a.Right), fmt.Sprint(a.Bottom))
	hide(cmd)
	var header [8]byte
	binary.LittleEndian.PutUint32(header[:4], uint32(f.w))
	binary.LittleEndian.PutUint32(header[4:], uint32(f.h))
	cmd.Stdin = io.MultiReader(bytes.NewReader(header[:]), bytes.NewReader(f.pix))
	var log bytes.Buffer
	cmd.Stderr = &log
	out, err := cmd.Output()
	if err != nil || !bytes.HasPrefix(out, []byte("Termolume")) {
		os.WriteFile(filepath.Join(folder, "SpeciesNet-error.log"), append(log.Bytes(), []byte(fmt.Sprint(err))...), 0600)
		return "", fmt.Errorf("SpeciesNet failed")
	}
	path := filepath.Join(folder, "SpeciesNet-"+time.Now().Format("20060102-150405")+".txt")
	if err = os.WriteFile(path, append([]byte("\ufeff"), out...), 0600); err != nil {
		return "", err
	}
	return path, nil
}
