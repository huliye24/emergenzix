package strategy

// ExtremeReversal provides a deterministic, offline simulation of a
// short‑term "extreme reversal" strategy. It scans a price history and
// reports the indices where a price jump exceeds a user‑supplied
// threshold (as a fraction, e.g. 0.05 for 5%). The strategy purposefully
// does not embed any side‑effects such as order placement – only the
// logic is exposed to keep the module testable.
//
// The returned slice contains the indices of the price points that mark
// the start of a reversal.  These indices are 0‑based and refer to the
// second element of each price jump.  For example, a reversal at
// prices[3] relative to prices[2] will contain the integer 3.
//
// The function is intentionally straightforward – it treats the price
// series as a closed portfolio of price observations and simply flags
// any change that exceeds the threshold.  No risk checks or trade
// execution logic are included.
//
// This file was added to satisfy the requirement of converting the legacy
// research hypothesis into an executable Go unit.
//
// The design follows the style used in other strategy files where a
// public struct holds the logic and a single method implements the
// core algorithm.
//
// Example usage:
//   e := ExtremeReversal{}
//   changes := e.Detect([]float64{100, 106, 95, 120}, 0.05)
//   // changes == []int{1, 3}
//
// The function does not panic on empty input; it simply returns
// an empty slice.

type KRAC140ExtremeReversal struct{}

// Detect returns the indices of price points that exceed the threshold
// relative to the previous point.
func (e *KRAC140ExtremeReversal) Detect(prices []float64, threshold float64) []int {
	if len(prices) < 2 || threshold <= 0 {
		return []int{}
	}
	var res []int
	for i := 1; i < len(prices); i++ {
		prev := prices[i-1]
		cur := prices[i]
		if prev == 0 {
			continue
		}
		pct := (cur - prev) / prev
		if pct > threshold {
			res = append(res, i)
		}
	}
	return res
}
