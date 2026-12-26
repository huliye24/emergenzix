package main

import (
	"context"
	"testing"
)

func TestHistReplayWrongGrant(t *testing.T) {
	w, j := histFixture(t)
	if _, e := w.command("submit", j); e != nil {
		t.Fatal(e)
	}
	j.Seq++
	if _, e := w.once(context.Background(), &j); e == nil {
		t.Fatal("grant mismatch")
	}
}
