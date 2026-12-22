// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"net"
	"testing"
	"time"
)

func TestRouteGate(t *testing.T) {
	for s, want := range map[string]bool{"192.168.42.20": true, "192.168.1.127": false, "192.168.42.1": false, "::1": false, "10.5.0.2": false} {
		if guideAddress(net.ParseIP(s)) != want {
			t.Fatal(s)
		}
	}
	s := watchReady(streamURL, func() bool { return false })
	defer s.cancel()
	for i := 0; i < 100 && !s.waiting.Load(); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if !s.waiting.Load() || s.attempt.Load() != 0 {
		t.Fatal("unexpected connection")
	}
	s.cancel()
	workers.Wait()
}
