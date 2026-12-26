package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

func TestHistPackageSmoke(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(exe)
	if e != nil {
		t.Fatal(e)
	}
	run := func() HistPackageSmoke {
		w, j := histFixture(t)
		if _, e := w.command("submit", j); e != nil {
			t.Fatal(e)
		}
		if _, e := w.once(context.Background(), nil); e != nil {
			t.Fatal(e)
		}
		r, e := w.command("result", j)
		if e != nil || r.State != "done" {
			t.Fatal(e)
		}
		proof := map[string]bool{"core": true, "worker": true, "build": true, "vet": true, "template": true, "transport": true, "replay": true}
		return HistPackageSmoke{fmt.Sprintf("%x", sha256.Sum256(data)), j.Source, r.Digest, HistModuleProtocol, histModuleBuildID(), HistWakeUnits(), proof}
	}
	a, b := run(), run()
	if e := a.Verify(b); e != nil {
		t.Fatal(e)
	}
	for k := range b.Tests {
		b.Tests[k] = false
		if a.Verify(b) == nil {
			t.Fatal(k)
		}
		b.Tests[k] = true
	}
	b.Units.Service = ""
	if a.Verify(b) == nil {
		t.Fatal("missing units")
	}
}
