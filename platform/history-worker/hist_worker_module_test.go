package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
)

func TestHistModuleNoSideEffects(t *testing.T) {
	var buf bytes.Buffer
	trap := func(context.Context, []string, io.Writer) error { t.Fatal("unexpected work"); return nil }
	h := HistModuleHandlers{RunOne: trap, DispatchOnce: trap}
	for _, args := range [][]string{nil, {"help"}, {"--help"}} {
		buf.Reset()
		if HistModuleRun(context.Background(), args, &buf, io.Discard, h) != 0 || buf.String() != "emx-history help | version\n" {
			t.Fatal(args, buf.String())
		}
	}
	buf.Reset()
	if HistModuleRun(context.Background(), []string{"version"}, &buf, io.Discard, h) != 0 {
		t.Fatal("version")
	}
	var v map[string]string
	if json.Unmarshal(buf.Bytes(), &v) != nil || len(v) != 2 || v["protocol"] != "emx-history/v1" || v["build"] == "" {
		t.Fatal(buf.String())
	}
}
func TestHistModuleRefusesUnbound(t *testing.T) {
	for _, op := range []string{"validate", "submit", "status", "result", "cancel", "dispatch-once", "run-one", "unknown", ""} {
		var out, diag bytes.Buffer
		if rc := HistModuleRun(context.Background(), []string{op}, &out, &diag, HistModuleHandlers{}); rc != 2 || out.Len() != 0 || diag.Len() == 0 {
			t.Fatal(op, rc)
		}
	}
}
func TestHistModuleRouting(t *testing.T) {
	n := 0
	h := HistModuleHandlers{RunOne: func(ctx context.Context, args []string, w io.Writer) error {
		n++
		if len(args) != 1 || args[0] != "test-id" {
			t.Fatal(args)
		}
		if n > 1 {
			return errors.New("internal")
		}
		return nil
	}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	run := func() int { return HistModuleRun(ctx, []string{"run-one", "test-id"}, io.Discard, io.Discard, h) }
	if run() != 0 || run() != 1 {
		t.Fatal("handler status")
	}
	cancel()
	if run() != 1 || n != 2 {
		t.Fatal("cancelled handler invoked")
	}
}
