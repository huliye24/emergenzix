package strategy

import (
	"sync"
	"testing"
	"time"
)

func TestKILRL25RoundLifecycle(t *testing.T) {
	aud := NewKILRL25Auditor()
	r1, err := aud.NewRound("R1", "", 1, 1, 10, 2)
	if err != nil {
		t.Fatalf("failed to create round: %v", err)
	}
	recs := []*KILRL25Receipt{
		{ID: "C1", KILRL25RoundID: r1.ID, Reward: 1.5},
		{ID: "C2", KILRL25RoundID: r1.ID, Reward: 2.0},
	}
	for _, rec := range recs {
		if err := aud.RecordReceipt(rec); err != nil {
			t.Fatalf("failed to record receipt: %v", err)
		}
	}
	if err := aud.CloseRound(r1.ID); err != nil {
		t.Fatalf("failed to close round: %v", err)
	}
	if err := aud.ValidateRound(r1.ID); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
}

func TestKILRL25DuplicateReceipt(t *testing.T) {
	aud := NewKILRL25Auditor()
	r, _ := aud.NewRound("R2", "", 1, 1, 10, 1)
	rec := &KILRL25Receipt{ID: "C1", KILRL25RoundID: r.ID, Reward: 1}
	if err := aud.RecordReceipt(rec); err != nil {
		t.Fatalf("initial record failed: %v", err)
	}
	if err := aud.RecordReceipt(rec); err == nil {
		t.Fatalf("expected duplicate receipt error")
	}
}

func TestKILRL25ParentNotClosed(t *testing.T) {
	aud := NewKILRL25Auditor()
	p, _ := aud.NewRound("P", "", 1, 1, 10, 1)
	// do not close p
	if _, err := aud.NewRound("C", p.ID, 1, 2, 10, 1); err == nil {
		t.Fatalf("expected error due to uncclosed parent")
	}
}

func TestKILRL25StalePolicy(t *testing.T) {
	aud := NewKILRL25Auditor()
	r1, _ := aud.NewRound("R1", "", 1, 2, 10, 1)
	if _, err := aud.NewRound("R2", r1.ID, 1, 1, 10, 1); err == nil {
		t.Fatalf("expected error due to stale policy version")
	}
	// close the parent before a valid newer-policy child round
	if err := aud.CloseRound(r1.ID); err != nil {
		t.Fatalf("close parent: %v", err)
	}
	if _, err := aud.NewRound("R2", r1.ID, 1, 3, 10, 1); err != nil {
		t.Fatalf("expected success with newer policy: %v", err)
	}
}

func TestKILRL25CrashResume(t *testing.T) {
	realAud := NewKILRL25Auditor()
	r, _ := realAud.NewRound("R3", "", 1, 1, 10, 1)
	rec := &KILRL25Receipt{ID: "C1", KILRL25RoundID: r.ID, Reward: 1}
	realAud.RecordReceipt(rec)
	realAud.CloseRound(r.ID)

	// serialize receipts slice
	recs := []*KILRL25Receipt{rec}
	// restart rebuild
	aud := KILRL25RebuildFromReceipts(recs)
	if err := aud.ValidateRound(r.ID); err == nil {
		t.Fatalf("validation should fail because round not closed in rebuilt state")
	}
	// close in rebuilt state
	aud.CloseRound(r.ID)
	if err := aud.ValidateRound(r.ID); err != nil {
		t.Fatalf("validation after rebuild and close failed: %v", err)
	}
}

func TestKILRL25AsyncReceipt(t *testing.T) {
	aud := NewKILRL25Auditor()
	r, _ := aud.NewRound("R4", "", 1, 1, 10, 1)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
		if err := aud.RecordReceipt(&KILRL25Receipt{ID: "C-async", KILRL25RoundID: r.ID, Reward: 1}); err != nil {
			t.Errorf("async record failed: %v", err)
		}
	}()
	wg.Wait()
	aud.CloseRound(r.ID)
	if err := aud.ValidateRound(r.ID); err != nil {
		t.Fatalf("validation failed after async receipt: %v", err)
	}
}
