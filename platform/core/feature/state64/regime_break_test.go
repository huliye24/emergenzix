package state64

import "testing"

func seq(val, length int) []int {
	s := make([]int, length)
	for i := range s {
		s[i] = val
	}
	return s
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
	missing := []int{0}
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
