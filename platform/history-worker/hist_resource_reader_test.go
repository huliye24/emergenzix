package main

import "testing"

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
