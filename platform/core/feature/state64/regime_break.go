package state64

// RegimeBreakDetect detects a confirmed regime shift in chronological matured
// binary forecast errors. Adjacent disjoint windows of windowSize are compared;
// a missed slot (0) resets the pending comparison. A change is reported only
// when a threshold exceedance is confirmed by the next evaluation without an
// opposite‑direction reversal. The returned slot is the start index of the
// second window of the confirmed change.
func RegimeBreakDetect(errors []int, windowSize, threshold int) (slot int, direction int, ok bool) {
	if windowSize <= 0 || threshold <= 0 || len(errors) < 2*windowSize {
		return 0, 0, false
	}

	// Helper to detect if a window contains a missing slot.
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

	// prefix sum array for O(1) window summation.
	pref := make([]int, len(errors)+1)
	for i, v := range errors {
		pref[i+1] = pref[i] + v
	}

	sum := func(start, end int) int { // end is exclusive
		return pref[end] - pref[start]
	}

	type pendingHit struct {
		slot int
		dir  int
	}
	var pending *pendingHit

	// initialise first window
	prevStart := 0
	prevSum := sum(prevStart, prevStart+windowSize)
	prevClean := !hasZero(errors[prevStart : prevStart+windowSize])

	for start := windowSize; start+windowSize <= len(errors); start += windowSize {
		curStart := start
		curSum := sum(curStart, curStart+windowSize)
		curClean := !hasZero(errors[curStart : curStart+windowSize])

		if !curClean {
			// Missing slot resets pending
			pending = nil
			prevStart = curStart
			prevSum = curSum
			prevClean = false
			continue
		}

		if !prevClean {
			prevStart = curStart
			prevSum = curSum
			prevClean = true
			continue
		}

		diff := curSum - prevSum

		if pending != nil {
			// A pending hit is confirmed if the direction of the diff matches.
			if diff != 0 && (diff > 0) != (pending.dir > 0) {
				pending = nil
				prevStart = curStart
				prevSum = curSum
				prevClean = true
				continue
			}
			return pending.slot, pending.dir, true
		}

		// Compute average window difference; threshold applies to per‑sample diff.
		avgDiff := abs(diff) / windowSize
		if avgDiff > threshold {
			dir := 1
			if diff < 0 {
				dir = -1
			}
			pending = &pendingHit{slot: curStart, dir: dir}
		}

		prevStart = curStart
		prevSum = curSum
		prevClean = curClean
	}

	// If a pending hit was set but no further window to confirm, return it.
	if pending != nil {
		return pending.slot, pending.dir, true
	}

	return 0, 0, false
}
