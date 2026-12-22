// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
)

var editing bool
var editIP string

func settings(x int, live bool) {
	label(x, 121, 244, 24, lang("SORGENTE  /  IPv4 privata", "SOURCE  /  Private IPv4"), 12, muted, false)
	ip := target()
	if editing {
		ip = editIP + "|"
	}
	btn(93, x, 150, 244, 33, ip, selected(editing), ses == nil)
	if editing {
		btn(94, x, 190, 118, 30, lang("Salva", "Save"), box, true)
		btn(95, x+125, 190, 119, 30, lang("Annulla", "Cancel"), box, true)
	} else {
		label(x, 185, 244, 30, lang("Disconnetti per cambiare IP", "Disconnect to edit IP"), 13, muted, false)
	}
	label(x, 223, 244, 24, "RTSP   ·   8554/video", 14, white, false)
	label(x, 255, 244, 24, lang("PROFILO WI-FI WINDOWS", "WINDOWS WI-FI PROFILE"), 12, muted, false)
	t := lang("Memorizza rete corrente", "Remember current network")
	if prefs.Wifi.Name != "" {
		t = lang("Rimuovi  ·  ", "Forget  ·  ") + prefs.Wifi.Name
	}
	btn(96, x, 284, 244, 33, t, selected(prefs.Wifi.Name != ""), !localView() && (live || prefs.Wifi.Name != ""))
	label(x, 320, 244, 25, lang("Richiede Auto ON al prossimo avvio", "Requires Auto ON on next launch"), 13, muted, false)
	btn(92, x, 360, 244, 35, lang("Modalità rossa   ·   N", "Red mode   ·   N"), selected(prefs.Night), true)
	label(x, 411, 244, 24, lang("MOVIMENTO  /  VISORE FISSO", "MOTION  /  FIXED CAMERA"), 12, muted, false)
	text := lang("Clip automatiche", "Automatic clips")
	if aiClips {
		text = "AI"
	}
	if events.active {
		text += "  ON"
	} else {
		text += "  OFF"
	}
	btn(97, x, 439, 244, 35, text, selected(events.active), live || events.active)
	label(x, 480, 244, 24, lang("5 s prima  +  10 s dopo", "5 s before  +  10 s after"), 14, muted, false)
	if !events.until.IsZero() {
		label(x, 506, 244, 23, lang("Evento in corso", "Event in progress"), 14, gold, false)
	}
}
func settingAction(id int) {
	switch id {
	case 92:
		prefs.Night = !prefs.Night
		original = nil
		tinted = nil
		savePrefs()
	case 93:
		if ses == nil {
			editing = true
			editIP = ""
			info = lang("Digita un IP privato e premi Invio. Esc annulla.", "Enter a private IP and press Enter. Esc cancels.")
		}
	case 94:
		if !editing || ses != nil {
			return
		}
		if camera(editIP) == "" {
			info = lang("IPv4 privata non valida", "Invalid private IPv4")
			return
		}
		if editIP != target() {
			prefs.Wifi = wifiProfile{}
		}
		prefs.Camera = editIP
		savePrefs()
		editing = false
		info = lang("Indirizzo salvato", "Address saved")
	case 95:
		editing = false
		info = ""
	case 96:
		if prefs.Wifi.Name != "" {
			allowJoin.Store(false)
			prefs.Wifi = wifiProfile{}
			savePrefs()
			info = lang("Profilo rimosso da Termolume", "Profile removed from Termolume")
			return
		}
		p := currentWifi(target())
		if p.Name == "" {
			info = lang("Profilo non disponibile. Controlla rete e autorizzazioni di posizione di Windows.", "Profile unavailable. Check network and Windows location permissions.")
			return
		}
		if us("MessageBoxW", hwnd, ws(fmt.Sprintf(lang("Con Auto ON, riconnettere la scheda libera a %s? Termolume salva solo nome del profilo e ID scheda.", "With Auto ON, reconnect the idle adapter to %s? Only the profile name and adapter ID are stored."), p.Name)), ws("Wi-Fi"), 0x124) == 6 {
			prefs.Wifi = p
			savePrefs()
			info = lang("Profilo salvato. Riapri Termolume per usarlo.", "Profile saved. Restart Termolume to use it.")
		}
	case 97:
		if events.active {
			stopEvents()
			aiClips = false
		} else if ses != nil && ses.current() != nil {
			events = motionState{active: true}
			clips.reset(15)
			info = lang("Movimento attivo. Controlla lo spazio su disco.", "Motion enabled. Check disk space.")
		}
	}
}
