package core

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAppendReplayAndChain(t *testing.T) {
	path := t.TempDir() + "/events.jsonl"
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ev1, err := l.Append(AppendInput{ID: "e1", Type: "marketdata.snapshot", Producer: "test",
		OccurredAt: time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC),
		Payload:    json.RawMessage(`{"symbol":"BTCUSDT"}`)})
	if err != nil {
		t.Fatal(err)
	}
	if ev1.Sequence != 1 || ev1.PrevHash != "" || ev1.Hash == "" {
		t.Fatalf("bad first event: %+v", ev1)
	}
	ev2, err := l.Append(AppendInput{ID: "e2", Type: "risk.snapshot", Producer: "test",
		Payload: json.RawMessage(`{"qty":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	if ev2.Sequence != 2 || ev2.PrevHash != ev1.Hash {
		t.Fatalf("bad chain: %+v", ev2)
	}
	events, err := l.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[1].ID != "e2" {
		t.Fatalf("unexpected replay: %+v", events)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Sequence() != 2 || reopened.LastHash() != ev2.Hash {
		t.Fatalf("reopen state mismatch")
	}
}

func TestDuplicateIDFails(t *testing.T) {
	l, err := Open(t.TempDir() + "/events.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(AppendInput{ID: "same", Type: "t", Producer: "p"}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(AppendInput{ID: "same", Type: "t", Producer: "p"}); err == nil {
		t.Fatal("duplicate ID must fail")
	}
}

func TestTamperFailsClosed(t *testing.T) {
	path := t.TempDir() + "/events.jsonl"
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(AppendInput{ID: "e1", Type: "t", Producer: "p"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), `"type":"t"`, `"type":"tampered"`, 1))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("tampered log must fail to open")
	}
}
