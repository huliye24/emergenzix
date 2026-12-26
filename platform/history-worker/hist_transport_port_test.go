package main

import (
	"context"
	"testing"
)

func TestHistTransport(t *testing.T) {
	w, j := histFixture(t)
	r, _ := histFixture(t)
	p := HistTransportPort{w.store, r.store, 1}
	ctx := context.Background()
	if _, e := p.localOrOffline(ctx, r, j, true); e == nil {
		t.Fatal("lost packet")
	}
	if p.send(j, 100) != nil || p.send(j, 120) != nil || p.send(j, 201) == nil {
		t.Fatal("retry")
	}
	a, e := p.localOrOffline(ctx, w, j, false)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		b, e := p.localOrOffline(ctx, r, j, true)
		if e != nil || a.Digest == "" || a != b {
			t.Fatal(e)
		}
	}
	p.Generation++
	if _, e := p.localOrOffline(ctx, r, j, true); e == nil {
		t.Fatal("generation")
	}
}
