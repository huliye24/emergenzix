package main

import (
	"context"
	"os"
	"testing"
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
