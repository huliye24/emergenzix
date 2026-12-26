package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestHistCommandStrict(t *testing.T) {
	w, j := histFixture(t)
	b, _ := json.Marshal(j)
	if r, e := histDecode(bytes.NewReader(b)); e != nil || r != j {
		t.Fatal(e)
	}
	for _, v := range []string{"{}", string(b) + "{}", string(b[:len(b)-1]) + ",\"live\":true}", string(b[:len(b)-1]) + ",\"seq\":1}"} {
		if _, e := histDecode(bytes.NewBufferString(v)); e == nil {
			t.Fatal(v)
		}
	}
	j.Expires = 100
	if _, e := w.command("submit", j); e == nil {
		t.Fatal("expired")
	}
}
