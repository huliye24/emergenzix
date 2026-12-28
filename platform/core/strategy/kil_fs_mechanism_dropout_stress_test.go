package strategy

import "testing"

func TestKILFS09StressComputation(t *testing.T) {
	factors := map[string]int{"A": 5, "B": 7, "C": 3}
	stress := KILFS09NewDropoutStress(factors)
	expected := 15 // 5+7+3
	if got := stress.KILFS09StressResult(); got != expected {
		t.Fatalf("unexpected stress result: got %d, want %d", got, expected)
	}
}

func TestKILFS09OverlapProcessing(t *testing.T) {
	// Map keys are unique; overlap count equals len
	m := map[string]int{"X": 1, "Y": 2}
	if got := KILFS09ProcessOverlaps(m); got != 2 {
		t.Fatalf("expected 2 overlaps, got %d", got)
	}
}

func TestKILFS09CompareWithBaseline(t *testing.T) {
	stress := KILFS09NewDropoutStress(map[string]int{"foo": 10})
	if !stress.KILFS09CompareWithBaseline(5) {
		t.Fatalf("expected stress to exceed baseline")
	}
	if stress.KILFS09CompareWithBaseline(15) {
		t.Fatalf("expected stress not to exceed higher baseline")
	}
}

func TestKILFS09Reset(t *testing.T) {
	r := KILFS09Reset()
	if r.KILFS09StressResult() != 0 {
		t.Fatalf("expected reset stress result to be 0, got %d", r.KILFS09StressResult())
	}
}
