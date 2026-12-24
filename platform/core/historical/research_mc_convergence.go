package historical

import (
	"fmt"
	"math"
)

// ConvergencePrefix holds convergence metrics at a particular checkpoint.
// Count is the number of outcomes processed up to the checkpoint (n).
// Mean is the arithmetic mean of those outcomes.
// SampleVar is the sample variance with (n-1) denominator.
// DeltaMean is the change in mean compared to the previous checkpoint
// SE is the standard error assuming i.i.d. design: sqrt(SampleVar/n).
// SEAssumed indicates whether the SE was computed (i.e. i.i.d. assumption met).
// If i.i.d. assumption is not given, SE will be zero and SEAssumed false.
// To guard against overflow the online algorithm uses Welford's method.
// The caller must provide checkpoints that are strictly increasing,
// start at least at 2, and not exceed len(outcomes).
// The function returns an error if checkpoints are invalid.
// If "iid" is false, SEAssumed will be false and SE will be 0.
func PrefixConvergence(outcomes []float64, checkpoints []int, iid bool) ([]ConvergencePrefix, error) {
	// validate checkpoints
	if len(checkpoints) == 0 {
		return []ConvergencePrefix{}, nil
	}
	n := len(outcomes)
	if n > 1000000 || len(checkpoints) > n {
		return nil, fmt.Errorf("design budget")
	}
	for i, c := range checkpoints {
		if c <= 1 {
			return nil, fmt.Errorf("checkpoint %d must be >=2", c)
		}
		if c > n {
			return nil, fmt.Errorf("checkpoint %d exceeds number of outcomes %d", c, n)
		}
		if i > 0 && checkpoints[i-1] >= c {
			return nil, fmt.Errorf("checkpoints must be strictly increasing")
		}
	}
	res := make([]ConvergencePrefix, 0, len(checkpoints))
	mean := 0.0
	m2 := 0.0
	count := 0
	prevMean := 0.0
	nextIdx := 0
	for _, val := range outcomes {
		count++
		// Welford update
		delta := val - mean
		mean += delta / float64(count)
		delta2 := val - mean
		m2 += delta * delta2
		if math.IsNaN(m2) || math.IsInf(m2, 0) || m2 < 0 {
			return nil, fmt.Errorf("invalid prefix moment")
		}
		if nextIdx < len(checkpoints) && count == checkpoints[nextIdx] {
			cr := ConvergencePrefix{Count: count, Mean: mean, SampleVar: 0, HasPrevious: nextIdx > 0, DeltaMean: mean - prevMean}
			if count > 1 {
				cr.SampleVar = m2 / float64(count-1)
			}
			if iid {
				cr.SE = math.Sqrt(cr.SampleVar / float64(count))
				cr.SEAssumed = true
			}
			res = append(res, cr)
			prevMean = mean
			nextIdx++
		}
	}
	if nextIdx < len(checkpoints) {
		return nil, fmt.Errorf("some checkpoints not reached")
	}
	return res, nil
}

// ConvergencePrefix defines the convergence metrics for a checkpoint.
type ConvergencePrefix struct {
	HasPrevious bool // The first delta uses zero as its origin.
	Count       int
	Mean        float64
	SampleVar   float64
	DeltaMean   float64
	SE          float64
	SEAssumed   bool
}
