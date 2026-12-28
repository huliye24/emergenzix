package state64

import (
	"fmt"
	"reflect"
	"testing"
)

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
	errs := []int{1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2}
	_, _, ok := RegimeBreakDetect(errs, 5, 5)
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
	if _, _, ok := RegimeBreakDetect(errs, 5, 1); ok {
		t.Fatal("unconfirmed two-window non-binary hit")
	}
	errs = append(errs, right...)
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

// Frozen baseline copied from the published pre-optimization detector at
// bc48f84387fba7ab75b017f4ac0d1ab6871cb58b. This is the semantic reference,
// not the regressed #1212 implementation. The original #722 optimization candidate
// source/paired benchmark output is not in that PR; do not infer its metrics.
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

// Fresh test-only experiment: one sequential traversal computes the sum and
// completeness of each visited disjoint window. No future windows are read.
// Keep the production implementation unchanged pending a measured decision.
func regime133SummaryExperiment(errors []int, w, threshold int) (slot, direction int, ok bool) {
	if w <= 0 || threshold <= 0 || len(errors) < 2*w {
		return 0, 0, false
	}
	summary := func(window []int) (int, bool) {
		total := 0
		for _, v := range window {
			if v == 0 {
				return 0, false
			}
			total += v
		}
		return total, true
	}
	prev, prevClean := summary(errors[:w])
	pending, pendingSlot, pendingDir := false, 0, 0
	for start := w; start+w <= len(errors); start += w {
		cur, clean := summary(errors[start : start+w])
		if !clean {
			pending = false
			prev, prevClean = cur, false
			continue
		}
		if !prevClean {
			prev, prevClean = cur, true
			continue
		}
		diff := cur - prev
		if pending {
			if diff != 0 && (diff > 0) != (pendingDir > 0) {
				pending = false
				prev = cur
				continue
			}
			return pendingSlot, pendingDir, true
		}
		magnitude := diff
		if magnitude < 0 {
			magnitude = -magnitude
		}
		if magnitude > threshold {
			pending = true
			pendingSlot = start
			pendingDir = 1
			if diff < 0 {
				pendingDir = -1
			}
		}
		prev = cur
	}
	return 0, 0, false
}

type regime133Outcome struct {
	slot, dir int
	ok        bool
}

func regime133Run(fn func([]int, int, int) (int, int, bool), x []int, w, t int) regime133Outcome {
	a, b, c := fn(x, w, t)
	return regime133Outcome{a, b, c}
}
func TestRegime133ExplicitBoundaries(t *testing.T) {
	cases := []struct {
		name   string
		x      []int
		w, thr int
		want   regime133Outcome
	}{
		{"empty", nil, 1, 1, regime133Outcome{}},
		{"short", []int{1}, 1, 1, regime133Outcome{}},
		{"invalid-window", []int{1, 4, 4}, 0, 1, regime133Outcome{}},
		{"negative-window", []int{1, 4, 4}, -1, 1, regime133Outcome{}},
		{"zero-threshold", []int{1, 4, 4}, 1, 0, regime133Outcome{}},
		{"negative-threshold", []int{1, 4, 4}, 1, -1, regime133Outcome{}},
		{"equality", []int{1, 2, 2}, 1, 1, regime133Outcome{}},
		{"confirmation-by-zero-diff", []int{1, 4, 4}, 1, 1, regime133Outcome{1, 1, true}},
		{"confirmation-by-small-same-diff", []int{1, 4, 5}, 1, 1, regime133Outcome{1, 1, true}},
		{"down-confirmation", []int{4, 1, 1}, 1, 1, regime133Outcome{1, -1, true}},
		{"opposite-cancel", []int{1, 4, 1, 1}, 1, 1, regime133Outcome{}},
		{"missing-clears-pending", []int{1, 4, 0, 4, 4}, 1, 1, regime133Outcome{}},
		{"consecutive-misses-reset", []int{1, 4, 0, 0, 4, 8, 8}, 1, 1, regime133Outcome{5, 1, true}},
		{"sum-not-average", []int{1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2}, 4, 2, regime133Outcome{4, 1, true}},
		{"complete-disjoint-windows", []int{1, 1, 4, 4, 4, 4}, 2, 1, regime133Outcome{2, 1, true}},
		{"truncated-tail", []int{1, 1, 4, 4, 4}, 2, 1, regime133Outcome{}},
		{"signed-nonbinary", []int{-7, -3, 2, 3, 2, 3}, 2, 1, regime133Outcome{2, 1, true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]int(nil), tc.x...)
			for _, fn := range []func([]int, int, int) (int, int, bool){reference133, RegimeBreakDetect, regime133SummaryExperiment} {
				if got := regime133Run(fn, tc.x, tc.w, tc.thr); got != tc.want {
					t.Fatalf("got %+v want %+v", got, tc.want)
				}
			}
			if !reflect.DeepEqual(before, tc.x) {
				t.Fatal("caller data changed")
			}
		})
	}
}
func TestRegime133Reference(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	for _, w := range []int{1, 3, 8, 64, 256} {
		for _, mode := range []string{"signed", "missing", "steady", "limits"} {
			x := make([]int, 100003)
			for i := range x {
				switch mode {
				case "signed":
					x[i] = (i*31+i/11)%17 - 8
				case "missing":
					x[i] = 1
					if i%(w+1) == 0 {
						x[i] = 0
					}
				case "steady":
					x[i] = 1
				case "limits":
					x[i] = []int{maxInt, minInt, -7, 1, 3, maxInt, 0}[i%7]
				}
			}
			before := append([]int(nil), x...)
			for _, n := range []int{0, 1, 3, 4*w - 1, 6 * w, len(x)} {
				for _, thr := range []int{0, 1, 8, 19, maxInt} {
					want := regime133Run(reference133, x[:n], w, thr)
					for _, fn := range []func([]int, int, int) (int, int, bool){RegimeBreakDetect, regime133SummaryExperiment} {
						if got := regime133Run(fn, x[:n], w, thr); got != want {
							t.Fatalf("mode=%s n=%d w=%d thr=%d got=%+v want=%+v", mode, n, w, thr, got, want)
						}
					}
				}
			}
			if !reflect.DeepEqual(before, x) {
				t.Fatal("input changed")
			}
		}
	}
}
func TestRegime133EarlyConfirmationPrefix(t *testing.T) {
	// A confirmed change must depend only on the first three windows. An
	// adversarial future tail cannot alter the already-confirmed slot/direction.
	for _, w := range []int{8, 64, 256} {
		prefix := append(seq(-1, w), seq(1, 2*w)...)
		sentinel := append(append([]int(nil), prefix...), seq(0, 100003)...)
		want := regime133Outcome{w, 1, true}
		for _, fn := range []func([]int, int, int) (int, int, bool){reference133, RegimeBreakDetect, regime133SummaryExperiment} {
			if a, b := regime133Run(fn, prefix, w, 1), regime133Run(fn, sentinel, w, 1); a != want || b != want {
				t.Fatal(a, b)
			}
		}
	}
}

var regime133Sink regime133Outcome

func BenchmarkRegime133(b *testing.B) {
	for _, w := range []int{8, 64, 256} {
		for _, n := range []int{3 * w, 1000, 100000} {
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
				want := regime133Run(reference133, x, w, 1)
				if regime133Run(RegimeBreakDetect, x, w, 1) != want || regime133Run(regime133SummaryExperiment, x, w, 1) != want {
					b.Fatal("fixture mismatch")
				}
				for _, impl := range []struct {
					name string
					fn   func([]int, int, int) (int, int, bool)
				}{{"baseline", RegimeBreakDetect}, {"summary", regime133SummaryExperiment}} {
					b.Run(fmt.Sprintf("n=%d/w=%d/%s/%s", n, w, mode, impl.name), func(b *testing.B) {
						b.ReportAllocs()
						b.ResetTimer()
						for i := 0; i < b.N; i++ {
							regime133Sink = regime133Run(impl.fn, x, w, 1)
						}
					})
				}
			}
		}
	}
}

func TestRegime133OversizedWindow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	if _, _, ok := RegimeBreakDetect([]int{1, 2, 3}, maxInt, 1); ok {
		t.Fatal("oversized window cannot be valid")
	}
}
