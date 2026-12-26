package main

import (
	"bytes"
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

func TestStudyRequest(t *testing.T) {
	good := `{"Trial":0,"BTC":1,"ETH":0,"Node":"khs"}`
	if _, e := histReadStudy(bytes.NewBufferString(good)); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{good + good, `{"Trial":155,"BTC":0,"ETH":0,"Node":"khs"}`, `{"Trial":0,"BTC":1,"ETH":7,"Node":"khs"}`, `{"Trial":0,"BTC":0,"ETH":0,"Node":"live"}`} {
		if _, e := histReadStudy(bytes.NewBufferString(bad)); e == nil {
			t.Fatal(bad)
		}
	}
}
