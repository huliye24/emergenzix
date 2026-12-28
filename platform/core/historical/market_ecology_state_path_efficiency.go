package historical

import (
	"errors"
	"math"
)

// PathEfficiencyResult holds analytic metrics for a frozen close price window.
// All fields are defined for a fully finite, non-empty price slice.
//
// NetChange is the signed difference between the last and first price.
// TotalAbsChange is the sum of absolute stepwise changes between successive prices.
// Flat indicates that all prices in the window are equal, resulting in a zero-length path.
// UpEfficiency and DownEfficiency represent the bounded direction efficiency for
// upward or downward net movement respectively. For a positive net change only
// UpEfficiency is defined (non‑zero); for a negative net change only
// DownEfficiency is defined. In the special case of a flat path both
// efficiencies are math.NaN.
//
// Note: A zero denominator (sum of absolute changes == 0) is treated as
// a flat path and efficiencies are undefined.
type PathEfficiencyResult struct {
	NetChange      float64
	TotalAbsChange float64
	UpEfficiency   float64
	DownEfficiency float64
	Flat           bool
}

// ComputePathEfficiency analyzes a frozen, finite close price window.
// The input slice must contain at least two positive, finite values.
// It does not modify the input.
//
// It returns an error if the data is incomplete (less than two), contains
// non‑positive, NaN or infinite values, or if any value overflows float64.
func ComputePathEfficiency(prices []float64) (*PathEfficiencyResult, error) {
	if len(prices) < 2 {
		return nil, errors.New("at least two price points required")
	}

	sumAbs := 0.0
	for i := 1; i < len(prices); i++ {
		p1 := prices[i-1]
		p2 := prices[i]
		if p1 <= 0 || p2 <= 0 {
			return nil, errors.New("non‑positive price detected")
		}
		if math.IsNaN(p1) || math.IsNaN(p2) || math.IsInf(p1, 0) || math.IsInf(p2, 0) {
			return nil, errors.New("invalid price value")
		}
		d := p2 - p1
		sumAbs += math.Abs(d)
	}

	net := prices[len(prices)-1] - prices[0]

	result := &PathEfficiencyResult{
		NetChange:      net,
		TotalAbsChange: sumAbs,
	}

	if sumAbs == 0 {
		// Flat path: efficiencies undefined but preserve denominator
		result.UpEfficiency = math.NaN()
		result.DownEfficiency = math.NaN()
		result.Flat = true
		return result, nil
	}

	efficiency := math.Abs(net) / sumAbs
	if net > 0 {
		result.UpEfficiency = efficiency
	} else if net < 0 {
		result.DownEfficiency = efficiency
	}
	return result, nil
}
