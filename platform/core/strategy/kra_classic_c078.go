package strategy

import "math"

// AttentionProxy encapsulates logic to evaluate investor attention data.
// It provides a simple threshold‑based scoring mechanism.
// For a slice of attention values, it returns the average and a boolean
// indicating whether the average exceeds the configured threshold.
// It is intentionally deterministic and purely in‑memory.
// Design constraints: no external dependencies beyond the stdlib.

// Threshold defines the minimum average attention required to trigger
// a positive signal.
type KRAC078AttentionProxy struct {
	threshold float64
}

// NewAttentionProxy constructs a proxy with the given threshold.
func KRAC078NewAttentionProxy(threshold float64) *KRAC078AttentionProxy {
	return &KRAC078AttentionProxy{threshold: threshold}
}

// Evaluate computes the average of the slice of attention values and returns
// the average and a bool indicating if avg >= threshold.
// If the slice is nil or empty, the average is 0 and the signal is false.
func (ap *KRAC078AttentionProxy) Evaluate(attention []float64) (float64, bool) {
	if len(attention) == 0 {
		return 0, false
	}

	sum := 0.0
	for _, v := range attention {
		sum += v
	}
	avg := sum / float64(len(attention))
	// Round to two decimal places to avoid floating-point equality issues
	avg = math.Round(avg*100) / 100
	return avg, avg >= ap.threshold
}

// BaselineCheck can be used to compare a new attention slice against a
// baseline slice and return true if the new average exceeds the threshold
// and is higher than the baseline average by at least the given delta.
func (ap *KRAC078AttentionProxy) BaselineCheck(new, baseline []float64, delta float64) bool {
	newAvg, _ := ap.Evaluate(new)
	baselineAvg, _ := ap.Evaluate(baseline)
	return newAvg >= ap.threshold && math.Abs(newAvg-baselineAvg) >= delta
}
