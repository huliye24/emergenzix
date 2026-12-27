package strategy

import (
	"testing"
)

func TestKRAC136BuildMidlineSegments_EmptyTarget(t *testing.T) {
	seg := KRAC136BuildMidlineSegments(0)
	if len(seg) != 0 {
		t.Fatalf("expected empty slice, got %v", seg)
	}
}

func TestKRAC136BuildMidlineSegments_SingleUnit(t *testing.T) {
	seg := KRAC136BuildMidlineSegments(1)
	if len(seg) != 1 || seg[0] != 1 {
		t.Fatalf("expected [1], got %v", seg)
	}
}

func TestKRAC136BuildMidlineSegments_KnownSequence(t *testing.T) {
	cases := []struct {
		target   int
		expected []int
	}{
		{10, []int{5, 2, 1, 1, 1}},
		{100, []int{50, 25, 12, 6, 3, 2, 1, 1}},
		{3, []int{1, 1, 1}},
	}
	for _, c := range cases {
		seg := KRAC136BuildMidlineSegments(c.target)
		if len(seg) != len(c.expected) {
			t.Fatalf("target %d: expected length %d, got %d", c.target, len(c.expected), len(seg))
		}
		for i, v := range c.expected {
			if seg[i] != v {
				t.Fatalf("target %d: expected element %d=%d, got %d", c.target, i, v, seg[i])
			}
		}
	}
}

func TestKRAC136ValidateSegments_SumsAndOrder(t *testing.T) {
	inputs := []struct {
		segments []int
		target   int
	}{
		{[]int{50, 25, 12, 6, 3, 2, 1, 1}, 100},
		{[]int{5, 2, 1, 1, 1}, 10},
		{[]int{}, 0},
	}
	for _, c := range inputs {
		if !KRAC136ValidateSegments(c.segments, c.target) {
			t.Fatalf("ValidateSegments failed for target %d with segments %v", c.target, c.segments)
		}
	}
}

func TestKRAC136ValidateSegments_Failure(t *testing.T) {
	// Sum mismatch
	if KRAC136ValidateSegments([]int{5, 4}, 10) {
		t.Fatalf("expected failure for sum mismatch")
	}
	// Non‑increasing order
	if KRAC136ValidateSegments([]int{1, 2}, 3) {
		t.Fatalf("expected failure for non‑increasing order")
	}
	// Negative segment
	if KRAC136ValidateSegments([]int{-1, 1}, 0) {
		t.Fatalf("expected failure for negative segment")
	}
}
