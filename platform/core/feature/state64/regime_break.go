package state64

// RegimeBreakDetect detects a confirmed regime shift in chronological matured
// binary forecast errors. Adjacent disjoint windows of windowSize are compared;
// a missed slot (0) resets the pending comparison. A change is reported only
// when a threshold exceedance is confirmed by the next evaluation without an
// opposite-direction reversal. The returned slot is the start index of the
// second window of the confirmed change.
func RegimeBreakDetect(errors []int, windowSize, threshold int) (slot int, direction int, ok bool) {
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
