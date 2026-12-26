package state64

import (
	"fmt"
	"testing"
)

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

// Frozen pre-optimization reference. The wide-window candidate regressed; retain original code.
func reference133(errors []int, windowSize, threshold int) (slot int, direction int, ok bool) {
	if windowSize <= 0 || threshold <= 0 || len(errors) < 2*windowSize {
		return 0, 0, false
	}
	sum := func(w []int) int {
		total := 0
		for _, v := range w {
			total += v
		}
		return total
	}
	hasZero := func(w []int) bool {
		for _, v := range w {
			if v == 0 {
				return true
			}
		}
		return false
	}
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	type pendingHit struct {
		slot int
		dir  int
	}
	var pending *pendingHit
	prev := errors[0:windowSize]
	prevClean := !hasZero(prev)
	for start := windowSize; start+windowSize <= len(errors); start += windowSize {
		cur := errors[start : start+windowSize]
		if hasZero(cur) {
			pending = nil
			prev = cur
			prevClean = false
			continue
		}
		if !prevClean {
			prev = cur
			prevClean = true
			continue
		}
		diff := sum(cur) - sum(prev)
		if pending != nil {
			// A hit is confirmed if the next evaluation does not reverse it.
			if diff != 0 && (diff > 0) != (pending.dir > 0) {
				pending = nil
				prev = cur
				continue
			}
			return pending.slot, pending.dir, true
		}
		if abs(diff) > threshold {
			dir := 1
			if diff < 0 {
				dir = -1
			}
			pending = &pendingHit{slot: start, dir: dir}
		}
		prev = cur
	}
	return 0, 0, false
}

func TestRegime133Reference(t *testing.T) {
	for _, w := range []int{1, 3, 8, 64, 256} {
		x := make([]int, 100003)
		for i := range x {
			x[i] = (i*31+i/11)%17 - 8
		}
		for _, n := range []int{0, 1, 3, 4*w - 1, 6 * w, len(x)} {
			for _, thr := range []int{0, 1, 8, 19} {
				a, b, c := RegimeBreakDetect(x[:n], w, thr)
				d, e, f := reference133(x[:n], w, thr)
				if a != d || b != e || c != f {
					t.Fatal(n, w, thr, a, b, c, d, e, f)
				}
			}
		}
	}
}
func BenchmarkRegime133(b *testing.B) {
	for _, n := range []int{1000, 100000} {
		for _, w := range []int{8, 64, 256} {
			for _, mode := range []string{"steady", "missing", "early"} {
				x := seq(1, n)
				switch mode {
				case "missing":
					for i := w; i < n; i += w + 1 {
						x[i] = 0
					}
				case "early":
					for i := 0; i < w; i++ {
						x[i] = -1
					}
				}
				b.Run(fmt.Sprintf("%d/%d/%s", n, w, mode), func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						RegimeBreakDetect(x, w, 1)
					}
				})
			}
		}
	}
}
