package main

import (
	"github.com/huliye24/emergenzix/platform/core/historical"
	"testing"
)

func TestHistResourceAdmission(t *testing.T) {
	if !histCapacity("MemAvailable: 2000000 kB", "some avg10=0.01", "100000 100000", "805306368") {
		t.Fatal("valid")
	}
	for _, v := range []string{"", "max", "1234", "99999999999"} {
		if histCapacity("MemAvailable: 2000000 kB", "some avg10=0.01", "100000 100000", v) {
			t.Fatal(v)
		}
	}
	if histCapacity("MemAvailable: 2000000 kB", "some avg10=12.3", "100000 100000", "805306368") {
		t.Fatal("pressure")
	}
}

func TestHistResourceInterval(t *testing.T) {
	p := historical.HistCPUEnvelope{Quota: 100000, Period: 100000, MemoryMax: 768 << 20, MemoryHigh: 512 << 20, CPUWeight: 25, IOWeight: 25, TasksMax: 64, TimeoutSec: 60, Slots: 1, Procs: 1, PrivateDevices: true, PrivateNetwork: true, ChildrenBound: true}
	for i := 0; i < 7; i++ {
		before := histResourceSample{TimeSec: 150, Idle: 10, Wait: 2, Total: 100}
		x := histResourceSample{200, 190, 195, 80, 4, 200, 4 << 30, p}
		switch i {
		case 1:
			before = histResourceSample{}
		case 2:
			x.Total = 10
		case 3:
			x.PaperSec = 0
		case 4:
			x.InferenceSec = 5
		case 5:
			x.Limits.MemoryMax = 0
		case 6:
			x.Wait = 1
		}
		idle, wait, ok := histResourceInterval(func() (histResourceSample, error) { return x, nil }, before, 201, p)
		if ok != (i == 0) || ok && (idle != .7 || wait != .02) {
			t.Fatal(i)
		}
	}
}
