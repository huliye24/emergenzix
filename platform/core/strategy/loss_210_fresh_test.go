package strategy

import "testing"

func TestFreshAccept(t *testing.T) {
	f := NewLoss210C4Fresh()
	if err := f.SetClose(47000); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	if err := f.SetTradable(46900); err != nil {
		t.Fatalf("SetTradable error: %v", err)
	}
	f.Validate()
	if !f.Accepted() {
		t.Fatalf("expected accepted, got rejected: %s", f.RejectedReason())
	}
}

func TestFreshRejectByDeviation(t *testing.T) {
	f := NewLoss210C4Fresh()
	if err := f.SetClose(45424.90); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	if err := f.SetTradable(46988.70); err != nil {
		t.Fatalf("SetTradable error: %v", err)
	}
	f.Validate()
	if f.Accepted() {
		t.Fatalf("expected rejection due to deviation")
	}
	if f.RejectedReason() == "" {
		t.Fatalf("expected non-empty rejection reason")
	}
}

func TestFreshRejectMissing(t *testing.T) {
	f := NewLoss210C4Fresh()
	if err := f.SetClose(47000); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	// Tradable not set
	f.Validate()
	if f.Accepted() {
		t.Fatalf("expected rejection due to missing tradable price")
	}
}

func TestFreshImmutable(t *testing.T) {
	f := NewLoss210C4Fresh()
	if err := f.SetClose(47000); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	if err := f.SetTradable(47000); err != nil {
		t.Fatalf("SetTradable error: %v", err)
	}
	f.Validate()
	if err := f.SetClose(47100); err == nil {
		t.Fatalf("expected error modifying after completion")
	}
}
