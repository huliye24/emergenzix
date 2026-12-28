package state64

import "testing"

// seq returns a slice of length `length` filled with `val`.
func seq(val, length int) []int {
	s := make([]int, length)
	for i := range s {
		s[i] = val
	}
	return s
}

// generateErrors repeats the given pattern until reaching `n` elements.
func generateErrors(n int, pattern []int) []int {
	if len(pattern) == 0 {
		return make([]int, n)
	}
	res := make([]int, n)
	for i := 0; i < n; i++ {
		res[i] = pattern[i%len(pattern)]
	}
	return res
}

func TestRegimeBreakNoAlarmStable(t *testing.T) {
	errs := seq(1, 50)
	_, _, ok := RegimeBreakDetect(errs, 5, 1)
	if ok {
		t.Fatalf("expected no alarm for stable series")
	}
}

func TestRegimeBreakAlarmAbrupt(t *testing.T) {
	left := seq(1, 20)
	right := seq(-1, 20)
	errs := append(left, right...)
	slot, dir, ok := RegimeBreakDetect(errs, 5, 1)
	if !ok {
		t.Fatalf("expected alarm but none detected")
	}
	if slot != 20 {
		t.Fatalf("expected slot 20, got %d", slot)
	}
	if dir != -1 {
		t.Fatalf("expected direction -1, got %d", dir)
	}
}

func TestRegimeBreakNoAlarmOutlier(t *testing.T) {
	errs := append(seq(1, 15), -1)
	errs = append(errs, seq(1, 14)...)
	_, _, ok := RegimeBreakDetect(errs, 5, 1)
	if ok {
		t.Fatalf("expected no alarm for single outlier")
	}
}

func TestRegimeBreakMissingResets(t *testing.T) {
	left := seq(1, 10)
	missing := []int{0, 0, 0, 0, 0}
	right1 := seq(1, 10)
	right2 := seq(-1, 10)
	errs := append(append(append(left, missing...), right1...), right2...)
	slot, dir, ok := RegimeBreakDetect(errs, 5, 1)
	if !ok {
		t.Fatalf("expected alarm after missing, got none")
	}
	if dir != -1 {
		t.Fatalf("expected direction -1, got %d", dir)
	}
	if slot <= 0 {
		t.Fatalf("slot should be positive, got %d", slot)
	}
}

// Additional tests to cover specification edge‑cases.

func TestRegimeBreakEmptyInput(t *testing.T) {
	_, _, ok := RegimeBreakDetect([]int{}, 4, 1)
	if ok {
		t.Fatalf("expected no alarm for empty input")
	}
}

func TestRegimeBreakShortLength(t *testing.T) {
	errs := seq(1, 7) // less than 2*windowSize(4*2=8)
	_, _, ok := RegimeBreakDetect(errs, 4, 1)
	if ok {
		t.Fatalf("expected no alarm for short input")
	}
}

func TestRegimeBreakZeroSlotReset(t *testing.T) {
	// first window includes zero, should reset pending.
	errs := []int{1, 0, 1, 1, 1, 3, 3, 3, 3, 3}
	_, _, ok := RegimeBreakDetect(errs, 5, 1)
	if ok {
		t.Fatalf("expected no alarm due to zero reset")
	}
}

func TestRegimeBreakEqualityBoundary(t *testing.T) {
	// diff equals threshold, should not trigger.
	errs := []int{1, 1, 1, 1, 1, 2, 2, 2, 2, 2}
	_, _, ok := RegimeBreakDetect(errs, 5, 1)
	if ok {
		t.Fatalf("expected no alarm for diff equal to threshold")
	}
}

func TestRegimeBreakConsecutiveMisses(t *testing.T) {
	left := seq(1, 10)
	miss1 := []int{0, 0, 0, 0, 0}
	miss2 := []int{0, 0, 0, 0, 0}
	right := seq(-1, 10)
	errs := append(append(append(left, miss1...), miss2...), right...)
	_, _, ok := RegimeBreakDetect(errs, 5, 1)
	if ok {
		t.Fatalf("expected no alarm due to consecutive missing slots")
	}
}

func TestRegimeBreakTruncatedTail(t *testing.T) {
	errs := seq(1, 12) // windowSize 5 -> two full windows, last 2 ignored
	_, _, ok := RegimeBreakDetect(errs, 5, 1)
	if ok {
		t.Fatalf("expected no alarm with truncated tail")
	}
}

func TestRegimeBreakNonBinarySignedInt(t *testing.T) {
	// values beyond {-1,0,1}
	left := []int{2, 2, 2, 2, 2}
	right := []int{-3, -3, -3, -3, -3}
	errs := append(left, right...)
	slot, dir, ok := RegimeBreakDetect(errs, 5, 1)
	if !ok || slot != 5 || dir != -1 {
		t.Fatalf("expected alarm with non-binary ints at slot 5, got slot=%d dir=%d ok=%v", slot, dir, ok)
	}
}

func TestRegimeBreakLargeDeterministicHistory(t *testing.T) {
	pattern := []int{1, -1, 2, -2, 3, -3, 4, -4}
	errs := generateErrors(5000, pattern) // 5000 items
	_, _, ok := RegimeBreakDetect(errs, 8, 2)
	if ok {
		t.Fatalf("expected no alarm in large deterministic history")
	}
}

func BenchmarkRegimeBreakDetectSmall(b *testing.B) {
	errs := seq(1, 1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RegimeBreakDetect(errs, 64, 1)
	}
}

func BenchmarkRegimeBreakDetectLarge(b *testing.B) {
	errs := seq(1, 100000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RegimeBreakDetect(errs, 256, 1)
	}
}
