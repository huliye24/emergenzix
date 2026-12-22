package strategy

import (
	"testing"
)

func TestKRAPriceUnits_Convert(t *testing.T) {
	// 100 and 1000 are common multipliers: 1 = 100 units = 1000 units.
	u100, err := NewKRAPriceUnits(100)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	u1000, err := NewKRAPriceUnits(1000)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	// Sample trade
	trace100 := KRATrace{Price: 500, Tick: 1, Amount: 200, Fee: 5, Qty: 200}
	// 500 * 100 = 50.0 price, 1 tick = 0.01
	// Convert to multiplier 1000 expected price 5000 (since 50.0 * 1000)
	trace1000, err := u100.Convert(trace100, 1000)
	if err != nil {
		t.Fatalf("convert error %v", err)
	}
	expected := KRATrace{Price: 5000, Tick: 10, Amount: 2000, Fee: 50, Qty: 2000}
	if trace1000 != expected {
		t.Fatalf("expected %v, got %v", expected, trace1000)
	}
	// Converting back should recover original
	back, err := u1000.Convert(trace1000, 100)
	if err != nil {
		t.Fatalf("back convert error %v", err)
	}
	if back != trace100 {
		t.Fatalf("round-trip mismatch: %v != %v", back, trace100)
	}
}

func TestKRAPriceUnits_Equal(t *testing.T) {
	u, _ := NewKRAPriceUnits(1000)
	src, _ := NewKRAPriceUnits(100)
	a, _ := src.Convert(KRATrace{Price: 1234, Tick: 2, Amount: 100, Fee: 1, Qty: 100}, 1000)
	b := KRATrace{Price: 12340, Tick: 20, Amount: 1000, Fee: 10, Qty: 1000}
	equal, err := u.Equal(a, b)
	if err != nil {
		t.Fatalf("equal error %v", err)
	}
	if !equal {
		t.Fatalf("expected equal traces")
	}
	// Negative test: differing value
	c := KRATrace{Price: 12341, Tick: 20, Amount: 1000, Fee: 10, Qty: 1000}
	equal, err = u.Equal(a, c)
	if err != nil {
		t.Fatalf("compare error %v", err)
	}
	if equal {
		t.Fatalf("expected not equal")
	}
}

func TestKRAPriceUnits_Overflow(t *testing.T) {
	u, _ := NewKRAPriceUnits(1000)
	// Use large value that will overflow when converting to multiplier 2000
	bigVal := int64(1<<63 - 1) // max int64
	trace := KRATrace{Price: bigVal, Tick: 1, Amount: 1, Fee: 1, Qty: 1}
	_, err := u.Convert(trace, 2000)
	if err == nil {
		t.Fatalf("expected overflow error")
	}
}
