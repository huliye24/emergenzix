package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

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

func TestHistArrivalManifest(t *testing.T) {
	root := t.TempDir()
	b := histBar{Start: 14400000, End: 28799999, Open: 2, Close: 2, High: 3, Low: 1}
	good := histTick{"BTCUSDT", "4h", true, 28800000, 28800003, b}
	makeInput := func(r histTick) histManifest {
		raw, _ := json.Marshal(r)
		hash := fmt.Sprintf("%x", sha256.Sum256(raw))
		if e := os.WriteFile(filepath.Join(root, hash+".jsonl"), raw, 0400); e != nil {
			t.Fatal(e)
		}
		return histManifest{hash, "BTCUSDT", "4h", int64(len(raw)), b.Start, b.End, 28800003, 1}
	}
	m := makeInput(good)
	for i := 0; i < 2; i++ {
		v, e := histReadObservations(root, m)
		if e != nil || len(v) != 1 || v[0].Received != good.Received {
			t.Fatal(e)
		}
	}
	for i := 0; i < 6; i++ {
		x := good
		switch i {
		case 0:
			x.Received = 0
		case 1:
			x.Received++
		case 2:
			x.Final = false
		case 3:
			x.Symbol = "ETHUSDT"
		case 4:
			x.Bar.End++
		case 5:
			x.Published = 0
		}
		if _, e := histReadObservations(root, makeInput(x)); e == nil {
			t.Fatal(i)
		}
	}
	x := m
	x.Size = 9 << 20
	if _, e := histReadObservations(root, x); e == nil {
		t.Fatal("size")
	}
	path := filepath.Join(root, m.Digest+".jsonl")
	os.Remove(path)
	raw, _ := json.Marshal(good)
	raw[len(raw)-1] = ' '
	if os.WriteFile(path, raw, 0400) != nil {
		t.Fatal("fixture")
	}
	if _, e := histReadObservations(root, m); e == nil {
		t.Fatal("corruption")
	}
}
