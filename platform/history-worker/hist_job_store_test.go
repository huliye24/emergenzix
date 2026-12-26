package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestHistStoreRecovery(t *testing.T) {
	w, j := histFixture(t)
	if e := os.Symlink("/nonexistent", w.store.file("current.json")); e != nil {
		t.Fatal(e)
	}
	if _, e := w.command("submit", j); e == nil {
		t.Fatal("symlink")
	}
	w, j = histFixture(t)
	state := histRecord{Job: j, State: "running", Attempt: 1}
	if e := w.store.save("current.json", state, false); e != nil {
		t.Fatal(e)
	}
	r, e := w.once(context.Background(), nil)
	if e != nil || r.State != "done" || r.Attempt != 2 {
		t.Fatal(r, e)
	}
	if e = w.store.save(j.receipt(), r, true); e != nil {
		t.Fatal("idempotence", e)
	}
	if e = w.store.save(j.receipt(), state, true); e == nil {
		t.Fatal("overwritten")
	}
	if e = w.store.save("current.json", state, false); e != nil {
		t.Fatal(e)
	}
	r, e = w.store.current()
	if e != nil || r.State != "done" {
		t.Fatal(r, e)
	}
}

func TestStoreBounds(t *testing.T) {
	w, _ := histFixture(t)
	for _, n := range []string{"../current.json", "other", "/tmp/escape"} {
		if w.store.save(n, 1, false) == nil {
			t.Fatal(n)
		}
	}
	if w.store.save("current.json", make([]byte, 9000), false) == nil {
		t.Fatal("oversize")
	}
}

func TestStorePackage(t *testing.T) {
	w, j := histFixture(t)
	if e := w.store.archive("inbox", j); e != nil {
		t.Fatal(e)
	}
	if e := w.store.archive("inbox", j); e != nil {
		t.Fatal(e)
	}
	j.BTC = j.BTC[1:] + "b"
	if w.store.archive("inbox", j) == nil {
		t.Fatal("conflict")
	}
	if w.store.archive("../", j) == nil {
		t.Fatal("escape")
	}
	if e := os.Symlink(string(w.store), w.store.file("results")); e != nil {
		t.Fatal(e)
	}
	if w.store.archive("results", j) == nil {
		t.Fatal("link")
	}
	p := w.store.file(".pending-old")
	if os.WriteFile(p, []byte("bad"), 0600) != nil {
		t.Fatal("fixture")
	}
	old := time.Now().Add(-48 * time.Hour)
	if os.Chtimes(p, old, old) != nil {
		t.Fatal("time")
	}
	if e := w.store.save("current.json", histRecord{Job: j, State: "queued"}, false); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("orphan")
	}
}
