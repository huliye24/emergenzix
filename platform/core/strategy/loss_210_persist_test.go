package strategy

import (
	"os"
	"testing"
	"time"
)

func TestLoss210Persist_StateIsolationAndRecovery(t *testing.T) {
	// use a temporary directory inside the repository so that file writes go to a
	// known, writable location.
	dir, err := os.MkdirTemp("", "loss210persist_test")
	if err != nil {
		t.Fatalf("cannot create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	// first instance, simulate exit.
	p, err := NewLoss210C5Persist(dir)
	if err != nil {
		t.Fatalf("cannot create persist instance: %v", err)
	}
	acct := "acctX"
	inst := "ETHUSDT"
	tsExit := int64(time.Now().UnixNano() / int64(time.Millisecond))
	p.UpdateExit(acct, inst, tsExit)
	if err := p.Save(); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	// new instance should load persisted watermark
	p2, err := NewLoss210C5Persist(dir)
	if err != nil {
		t.Fatalf("cannot create second instance: %v", err)
	}

	// signal at the exit timestamp should be blocked
	if p2.Allowed(acct, inst, tsExit) {
		t.Fatalf("timestamp equal to exit should be rejected after recovery")
	}
	// newer timestamp should be allowed
	if !p2.Allowed(acct, inst, tsExit+1) {
		t.Fatalf("timestamp after exit should be allowed after recovery")
	}
	// confirm watermark restoration
	if wm := p2.Watermark(acct, inst); wm != tsExit {
		t.Fatalf("restored watermark %d, expected %d", wm, tsExit)
	}
	// cross-key isolation: different instrument should still be allowed
	if !p2.Allowed(acct, "BTCUSDT", tsExit+1) {
		t.Fatalf("different instrument should remain allowed")
	}
}

func TestLoss210Persist_TemporalSkipping_OnClose(t *testing.T) {
	dir, err := os.MkdirTemp("", "loss210persist_test")
	if err != nil {
		t.Fatalf("cannot create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	p, err := NewLoss210C5Persist(dir)
	if err != nil {
		t.Fatalf("cannot create persist instance: %v", err)
	}
	acct := "acctY"
	inst := "BTCUSDT"
	tsClose := int64(5000) // arbitrary timestamp
	// simulate close before any exit
	p.UpdateClose(acct, inst, tsClose)
	if err := p.Load(); err != nil {
		t.Fatalf("load error: %v", err)
	}
	// After persisting, watermark should be tsClose, so any older or equal ts
	// should be rejected
	if p.Allowed(acct, inst, tsClose) {
		t.Fatalf("exact close timestamp should be rejected after commit")
	}
	if p.Allowed(acct, inst, tsClose-1) {
		t.Fatalf("earlier timestamp should be rejected after commit")
	}
	// newer timestamp should be allowed
	if !p.Allowed(acct, inst, tsClose+1) {
		t.Fatalf("later timestamp should be allowed after commit")
	}
}
