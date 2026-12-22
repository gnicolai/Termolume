// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var wlan = syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "wlanapi.dll"))
var iphlp = syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "iphlpapi.dll"))

func wlanHandle() uintptr {
	var h uintptr
	var v uint32
	rc, _, _ := wlan.NewProc("WlanOpenHandle").Call(2, 0, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&h)))
	if rc != 0 {
		return 0
	}
	return h
}
func networkID(ip string) (id [16]byte) {
	local := localIP(ip)
	if local == nil {
		return
	}
	adapters, _ := net.Interfaces()
	for _, a := range adapters {
		addrs, _ := a.Addrs()
		for _, addr := range addrs {
			v, _, _ := net.ParseCIDR(addr.String())
			if !v.Equal(local) {
				continue
			}
			var luid uint64
			r, _, _ := iphlp.NewProc("ConvertInterfaceIndexToLuid").Call(uintptr(a.Index), uintptr(unsafe.Pointer(&luid)))
			if r == 0 {
				iphlp.NewProc("ConvertInterfaceLuidToGuid").Call(uintptr(unsafe.Pointer(&luid)), uintptr(unsafe.Pointer(&id)))
			}
			return
		}
	}
	return
}
func queryWLAN(h uintptr, id [16]byte, op uintptr) (state uint32, name string) {
	var n uint32
	var data unsafe.Pointer
	rc, _, _ := wlan.NewProc("WlanQueryInterface").Call(h, uintptr(unsafe.Pointer(&id)), op, 0, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&data)), 0)
	if rc != 0 || data == nil {
		return
	}
	defer wlan.NewProc("WlanFreeMemory").Call(uintptr(data))
	if n >= 4 {
		state = *(*uint32)(data)
	}
	if op == 7 && n >= 520 {
		name = syscall.UTF16ToString((*[256]uint16)(unsafe.Add(data, 8))[:])
	}
	return
}
func currentWifi(ip string) (p wifiProfile) {
	p.GUID = networkID(ip)
	h := wlanHandle()
	if h == 0 {
		return
	}
	defer wlan.NewProc("WlanCloseHandle").Call(h, 0)
	_, p.Name = queryWLAN(h, p.GUID, 7)
	return
}

var allowJoin atomic.Bool

func autoReady(ip string, p wifiProfile) func() bool {
	var last time.Time
	return func() bool {
		if p.Name == "" || !allowJoin.Load() {
			return ip != guideIP || guideRoute()
		}
		h := wlanHandle()
		if h == 0 {
			return false
		}
		defer wlan.NewProc("WlanCloseHandle").Call(h, 0)
		state, _ := queryWLAN(h, p.GUID, 6)
		if state == 1 {
			_, name := queryWLAN(h, p.GUID, 7)
			return name == p.Name && networkID(ip) == p.GUID && (ip != guideIP || guideRoute())
		}
		if state == 4 && time.Since(last) > 10*time.Second {
			last = time.Now()
			name, err := syscall.UTF16PtrFromString(p.Name)
			if err != nil {
				return false
			}
			params := struct {
				Mode         uint32
				Profile      *uint16
				SSID, BSSIDs uintptr
				BSS, Flags   uint32
			}{Profile: name, BSS: 1}
			if !allowJoin.Load() {
				return false
			}
			rc, _, _ := wlan.NewProc("WlanConnect").Call(h, uintptr(unsafe.Pointer(&p.GUID)), uintptr(unsafe.Pointer(&params)), 0)
			runtime.KeepAlive(name)
			if rc != 0 {
				note("Wi-Fi: " + p.Name + " ?")
			}
		}
		return false
	}
}
