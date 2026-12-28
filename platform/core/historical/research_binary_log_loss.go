package historical

import (
	"math"
)

// LogLossResult holds the aggregate binary logarithmic loss statistics.
// Average is the average per‑row loss over finite rows with positive loss.
// N is the number of finite rows. InfCount counts rows with infinite loss
// due to impossible probability or invalid inputs.
type T900x177LogLossResult struct {
	Average  float64
	N        int
	InfCount int
}

// ComputeBinaryLogLoss returns the per‑row binary log likelihood loss for
// paired arrays of probabilities `p` and binary outcomes `y`.
// `p` must be in [0,1] and `y` must be 0 or 1. The slices must be of equal
// non‑empty length; otherwise the function returns a LogLossResult with
// zero statistics.
// Rows that contain probabilities outside [0,1], NaNs, or invalid labels
// contribute a count to InfCount but are excluded from the finite loss
// average. If all rows are invalid, Avg will be NaN. Rows with a loss of
// zero contribute to N but are not counted in the average divisor.
func T900x177ComputeBinaryLogLoss(p []float64, y []int) T900x177LogLossResult {
	if len(p) == 0 || len(p) != len(y) {
		return T900x177LogLossResult{}
	}

	var finiteSum float64
	var finiteCount int
	var positiveCount int
	infCount := 0

	for i := 0; i < len(p); i++ {
		pi := p[i]
		yi := y[i]
		// Validate probability range.
		if pi < 0 || pi > 1 || math.IsNaN(pi) {
			infCount++
			continue
		}
		// Validate label.
		if yi != 0 && yi != 1 {
			infCount++
			continue
		}
		// Handle impossible outcomes.
		if (pi == 0 && yi == 1) || (pi == 1 && yi == 0) {
			infCount++
			continue
		}
		var loss float64
		if yi == 1 {
			loss = -math.Log(pi)
		} else {
			loss = -math.Log1p(-pi)
		}
		finiteCount++
		if loss > 0 {
			positiveCount++
			finiteSum += loss
		}
	}

	var avg float64
	if finiteCount == 0 {
		avg = math.NaN()
	} else if positiveCount > 0 {
		avg = finiteSum / float64(positiveCount)
	} else {
		// All finite rows have zero loss.
		avg = 0
	}

	return T900x177LogLossResult{Average: avg, N: finiteCount, InfCount: infCount}
}
