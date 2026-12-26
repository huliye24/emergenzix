package main

import (
	"strings"
	"testing"
)

func TestHistWakeTemplate(t *testing.T) {
	u := HistWakeUnits()
	for _, s := range []string{"PrivateDevices=yes", "PrivateNetwork=yes", "Type=oneshot", "ProtectSystem=strict", "MemoryMax=", "CPUQuota=", "TimeoutStartSec=", "User=ksl-history"} {
		if !strings.Contains(u.Service, s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"PathExists", "Restart=", "OnUnitActiveSec", "/home/", "/emx-work", "API_KEY", "sudo"} {
		if strings.Contains(u.Service+u.Timer+u.Path, s) {
			t.Fatal(s)
		}
	}
	if !strings.Contains(u.Path, "/wake") || HistWakeAt(false, 1, 3) != 0 || HistWakeAt(true, 5, 4) != 5 || HistWakeAt(true, 5, 10) != 10 || HistWakeAt(true, 5, 200) != 65 {
		t.Fatal("deadline")
	}
}
