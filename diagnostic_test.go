// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBambiReport(t *testing.T) {
	py, e := exec.LookPath("python")
	if e != nil {
		t.Fatal(e)
	}
	if dir := os.Getenv("TEST_LITERT_DIR"); dir != "" {
		py = filepath.Join(dir, "venv/bin/python")
	}
	folder = t.TempDir()
	code := `
import numpy as np
class Pic:
    shape=(80,100,3)
    def __init__(self,b=False): self.black=b
    def __rsub__(self,x): return Pic(True)
def unpack(buf,w,h,inv):
    assert (w,h,len(buf))==(100,80,24000)
    return np.zeros((h,w,3),dtype=np.uint8)
class Column:
    def __init__(self,v): self.v=v
    def tolist(self): return self.v
class Wildlife:
    def __init__(self):self.net=self
    def predict(self,source,imgsz,**kw):
        assert kw['conf']==.01 and imgsz in [320,640,960]
        self.boxes=self
        self.xyxyn=Column([[.1,.1,.3,.3],[.6,.6,.8,.8]])
        self.conf=Column([.08 if not source[0,0,0]>200 else .11,.75])
        self.cls=Column([2,0])
        return [self]
    def detect(self,image):return [dict(C=0,S=.75,L=.6,T=.6,R=.8,B=.8)]
`
	if e = os.WriteFile(filepath.Join(folder, "wildlife.py"), []byte(code), 0600); e != nil {
		t.Fatal(e)
	}
	f := &frame{100, 80, 300, make([]byte, 24000), time.Now()}
	for _, en := range []bool{false, true} {
		var a *annotation
		if !en {
			a = &annotation{Left: .1, Top: .1, Right: .3, Bottom: .3}
		}
		var report diagnosticResult
		path, e := runEngine(py, folder, f, a, en, &report, "BAMBI", true)
		if e != nil {
			b, _ := os.ReadFile(filepath.Join(folder, "BAMBI-error.log"))
			t.Fatal(e, string(b))
		}
		b, _ := os.ReadFile(path)
		s := string(b)
		if strings.Count(s, "BASE 640") != 2 || strings.Count(s, "TEST 960") != 2 || !strings.Contains(s, "8.0%") || !strings.Contains(s, "11.0%") || !strings.Contains(s, "75.0%") || !en && (!strings.Contains(s, " OUT") || len(report.Maps) != 12 || !report.Maps[1].Boxes[0].Inside || report.Maps[1].Boxes[1].Inside) {
			t.Fatal(s)
		}
	}
}
