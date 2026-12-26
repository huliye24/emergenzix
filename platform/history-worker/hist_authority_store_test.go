package main

import (
	"os"
	"strings"
	"testing"
)

func TestHistAuthorityStore(t *testing.T) {
	a := HistAuthorityStore{histStore(t.TempDir())}
	k := strings.Repeat("1", 64)
	d := strings.Repeat("2", 64)
	ch := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { _, e := a.change(k, 0, 1, 1, 9, "", false); ch <- e }()
	}
	e1, e2 := <-ch, <-ch
	if (e1 == nil) == (e2 == nil) {
		t.Fatal(e1, e2)
	}
	if _, e := a.change(k, 1, 2, 10, 20, "", false); e == nil {
		t.Fatal("no exit proof")
	}
	if _, e := a.change(k, 1, 2, 10, 20, "", true); e != nil {
		t.Fatal(e)
	}
	if _, e := a.change(k, 1, 1, 11, 20, d, false); e == nil {
		t.Fatal("stale")
	}
	if _, e := a.change(d, 2, 2, 11, 20, d, false); e == nil {
		t.Fatal("wrong key")
	}
	if e := os.WriteFile(a.Root.file("authority/.stage-abandoned"), []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if _, e := a.change(k, 2, 2, 11, 20, d, false); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := a.change(k, 2, 2, 11, 20, k, false); e == nil {
		t.Fatal("overwrite")
	}
}
