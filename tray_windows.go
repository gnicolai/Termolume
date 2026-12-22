// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"syscall"
	"unsafe"
)

const trayMsg = 0x8001

var tray struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, Mask        uint32
	Info               [256]uint16
	Version            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               [16]byte
	Balloon            uintptr
}
var taskbarMsg uintptr
var trayOK bool

func notify(op uintptr) bool {
	return call(syscall.NewLazyDLL("shell32.dll"), "Shell_NotifyIconW", op, ptr(&tray)) != 0
}
func initTray(instance uintptr) {
	taskbarMsg = us("RegisterWindowMessageW", ws("TaskbarCreated"))
	tray.Size = uint32(unsafe.Sizeof(tray))
	tray.Window = hwnd
	tray.ID = 1
	tray.Flags = 7
	tray.Message = trayMsg
	tray.Icon = us("LoadImageW", instance, 1, 1, 16, 16, 0)
	if tray.Icon == 0 {
		return
	}
	us("SendMessageW", hwnd, 0x80, 0, tray.Icon)
	us("SendMessageW", hwnd, 0x80, 1, us("LoadImageW", instance, 1, 1, 32, 32, 0x8000))
	copy(tray.Tip[:], syscall.StringToUTF16("Termolume 0.13"))
	trayOK = notify(0)
}
func restore() {
	if us("IsIconic", hwnd) != 0 {
		us("ShowWindow", hwnd, 9)
	} else {
		us("ShowWindow", hwnd, 5)
	}
	us("SetForegroundWindow", hwnd)
}
func trayClick(l uintptr) {
	switch l {
	case 0x202:
		restore()
	case 0x205:
		menu := us("CreatePopupMenu")
		if menu == 0 {
			return
		}
		defer us("DestroyMenu", menu)
		for i, t := range []string{lang("Apri Termolume", "Open Termolume"), lang("Modalità rossa", "Red mode"), lang("Apri cartella", "Open folder"), lang("Esci", "Exit")} {
			var flag uintptr
			if i == 1 && prefs.Night {
				flag = 8
			}
			us("AppendMenuW", menu, flag, uintptr(i+1), ws(t))
		}
		var p [2]int32
		us("GetCursorPos", ptr(&p))
		us("SetForegroundWindow", hwnd)
		id := us("TrackPopupMenu", menu, 0x102, uintptr(p[0]), uintptr(p[1]), 0, hwnd, 0)
		us("PostMessageW", hwnd, 0, 0, 0)
		switch id {
		case 1:
			restore()
		case 2:
			action(92)
		case 3:
			action(5)
		case 4:
			us("PostMessageW", hwnd, 0x10, 0, 0)
		}
	}
}

var lastTip string

func updateTray() {
	if !trayOK {
		return
	}
	t := "Termolume 0.13"
	if rec != nil {
		t += "  |  REC"
	}
	if events.active {
		if aiClips {
			t += "  |  AI"
		} else {
			t += "  |  MOTION"
		}
	}
	if ses != nil {
		if ses.current() != nil {
			t += "  |  LIVE"
		} else {
			t += "  |  ..."
		}
	}
	if t != lastTip {
		copy(tray.Tip[:], syscall.StringToUTF16(t))
		notify(1)
		lastTip = t
	}
}
