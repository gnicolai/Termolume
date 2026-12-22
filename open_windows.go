// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

type openDialog struct {
	size                           uint32
	owner, instance                uintptr
	filter, custom                 *uint16
	maxCustom, index               uint32
	file                           *uint16
	maxFile                        uint32
	fileTitle                      *uint16
	maxTitle                       uint32
	dir, title                     *uint16
	flags                          uint32
	offset, extension              uint16
	def                            *uint16
	data, hook, template, reserved uintptr
	res, flagsEx                   uint32
}

func localView() bool { return ses != nil && ses.local }
func chooseFile() {
	if rec != nil || events.active {
		us("MessageBoxW", hwnd, ws(lang("Ferma le registrazioni prima di aprire un file.", "Stop recording before opening a file.")), ws("Termolume"), 0x40)
		return
	}
	filter := syscall.StringToUTF16("Video e foto / Video and photos|*.mp4;*.mov;*.m4v;*.mkv;*.webm;*.avi;*.png;*.jpg;*.jpeg|")
	for i, v := range filter {
		if v == 124 {
			filter[i] = 0
		}
	}
	b := make([]uint16, 32768)
	d := &openDialog{owner: hwnd, filter: &filter[0], file: &b[0], maxFile: uint32(len(b)), flags: 0x80000 | 0x1000 | 0x800 | 8 | 4, index: 1}
	d.size = uint32(unsafe.Sizeof(*d))
	ok, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(d)))
	runtime.KeepAlive(filter)
	if ok != 0 {
		openMedia(syscall.UTF16ToString(b))
	}
}
func openMedia(path string) {
	disconnect()
	editing = false
	ses = playFile(path)
	if ses == nil {
		info = lang("File locale non supportato", "Unsupported local file")
		return
	}
	fps = 0
	previous = 0
	maxGap = 0
	lastCheck = time.Now()
	tab = 4
	info = lang("File in ciclo. Scegli MegaDetector e attiva AI. Ctrl+O apre un altro file.", "Looping file. Choose MegaDetector and start AI. Ctrl+O opens another file.")
}
func readClip() *frame {
	if us("OpenClipboard", hwnd) == 0 {
		return nil
	}
	defer us("CloseClipboard")
	h := us("GetClipboardData", 8)
	if h == 0 {
		return nil
	}
	k := syscall.NewLazyDLL("kernel32.dll")
	n := call(k, "GlobalSize", h)
	if n < 40 || n > 70<<20 {
		return nil
	}
	p := call(k, "GlobalLock", h)
	if p == 0 {
		return nil
	}
	defer call(k, "GlobalUnlock", h)
	return clipboardDIB(unsafe.Slice((*byte)(unsafe.Pointer(p)), int(n)))
}
func pasteImage() {
	if rec != nil || events.active {
		info = lang("Ferma le registrazioni prima di incollare.", "Stop recording before pasting.")
		return
	}
	f := readClip()
	if f == nil {
		info = lang("Immagine non disponibile. Ritaglia con Win+Maiusc+S e riprova.", "No image. Use Win+Shift+S and retry.")
		return
	}
	disconnect()
	editing = false
	ses = repeatImage(f)
	fps = 0
	previous = 0
	maxGap = 0
	lastCheck = time.Now()
	tab = 4
	info = lang("Foto dagli appunti. Scegli MegaDetector e attiva AI.", "Clipboard image. Select MegaDetector and start AI.")
}
