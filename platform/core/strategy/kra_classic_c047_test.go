package strategy

import "testing"

func TestT900x360RecoverCount_basic(t *testing.T) {
	// basic ascending timestamps
	ts := []int{1, 6, 10, 13, 20}
	// window 5: 6-1=5 <=5 count; 10-6=4 <=5; 13-10=3 <=5; 20-13=7 >5
	// expect 3 recoveries
	if got := T900x360RecoverCount(ts, 5); got != 3 {
		t.Fatalf("expected 3 recoveries, got %d", got)
	}
}

func TestT900x360RecoverCount_no_pairs(t *testing.T) {
	// single element, no pairs
	ts := []int{42}
	if got := T900x360RecoverCount(ts, 10); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}

func TestT900x360RecoverCount_no_recovery(t *testing.T) {
	// gap larger than window
	ts := []int{1, 10, 25, 50}
	if got := T900x360RecoverCount(ts, 5); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}
