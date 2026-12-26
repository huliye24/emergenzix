package main

import "testing"

func TestHistClosedWindow(t *testing.T) {
	a := make([]histBar, 310)
	for i := range a {
		start := int64(1640995200000 + (55+i)*86400000)
		a[i] = histBar{Start: start, End: start + 86399999, Open: 2, High: 3, Low: 1, Close: 2}
	}
	if _, e := histCheck("BTCUSDT", "1d", a, 0); e != nil {
		t.Fatal(e)
	}
	a[0].Start++
	if _, e := histCheck("BTCUSDT", "1d", a, 0); e == nil {
		t.Fatal("misaligned")
	}
}
