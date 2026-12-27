package strategy

import "testing"

func TestKRAC129ClassicC129Accept(t *testing.T) {
	k := KRAC129NewKRAClassicC129()
	if err := k.SetClose(50.0); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	if err := k.SetEntry(48.5); err != nil {
		t.Fatalf("SetEntry error: %v", err)
	}
	if err := k.SetStop(49.75); err != nil {
		t.Fatalf("SetStop error: %v", err)
	}
	k.Validate()
	if !k.Accepted() {
		t.Fatalf("expected accepted, got rejected: %s", k.RejectedReason())
	}
}

func TestKRAC129ClassicC129RejectStop(t *testing.T) {
	k := KRAC129NewKRAClassicC129()
	if err := k.SetClose(50.0); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	if err := k.SetEntry(49.0); err != nil {
		t.Fatalf("SetEntry error: %v", err)
	}
	// Stop too far: difference 1.5 > 0.5% of 50
	if err := k.SetStop(48.2); err != nil {
		t.Fatalf("SetStop error: %v", err)
	}
	k.Validate()
	if k.Accepted() {
		t.Fatalf("expected rejection due to stop distance")
	}
	if k.RejectedReason() == "" {
		t.Fatalf("expected non-empty rejection reason")
	}
}

func TestKRAC129ClassicC129RejectRatio(t *testing.T) {
	k := KRAC129NewKRAClassicC129()
	if err := k.SetClose(50.0); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	// Small profit only 0.5
	if err := k.SetEntry(49.6); err != nil {
		t.Fatalf("SetEntry error: %v", err)
	}
	if err := k.SetStop(49.9); err != nil {
		t.Fatalf("SetStop error: %v", err)
	}
	k.Validate()
	if k.Accepted() {
		t.Fatalf("expected rejection due to PL ratio")
	}
	if k.RejectedReason() == "" {
		t.Fatalf("expected non-empty rejection reason")
	}
}

func TestKRAC129ClassicC129Missing(t *testing.T) {
	k := KRAC129NewKRAClassicC129()
	if err := k.SetClose(50.0); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	// Missing entry and stop
	k.Validate()
	if k.Accepted() {
		t.Fatalf("expected rejection due to missing price")
	}
	if k.RejectedReason() == "" {
		t.Fatalf("expected non-empty rejection reason")
	}
}

func TestKRAC129ClassicC129Immutable(t *testing.T) {
	k := KRAC129NewKRAClassicC129()
	if err := k.SetClose(50.0); err != nil {
		t.Fatalf("SetClose error: %v", err)
	}
	if err := k.SetEntry(48.5); err != nil {
		t.Fatalf("SetEntry error: %v", err)
	}
	if err := k.SetStop(49.75); err != nil {
		t.Fatalf("SetStop error: %v", err)
	}
	k.Validate()
	if err := k.SetClose(51.0); err == nil {
		t.Fatalf("expected error modifying after completion")
	}
}
