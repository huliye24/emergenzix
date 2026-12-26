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
