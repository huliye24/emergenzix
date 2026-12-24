package historical

import (
	"errors"
	"math"
)

// BipowerResult holds computed variance statistics.
// RV is the sum of squared log returns, BV is (π/2)×sum|r_i||r_{i-1}|.
// SignedDifference is RV-BV, ExcessPositive is the non‑negative excess when RV exceeds BV.
// All computations guard against NaN, Inf, overflow, and input mutation.
// No annualisation or jump detection is performed.
type BipowerResult struct {
	RV               float64
	BV               float64
	SignedDifference float64
	ExcessPositive   float64
}

// RealizedVarianceAndBipower computes realized variance and bipower variation
// from a slice of log returns.  The input must contain at least two values
// and have no NaNs or Infs.  It validates against floating‑point overflow.
func RealizedVarianceAndBipower(returns []float64) (BipowerResult, error) {
	if len(returns) < 2 || len(returns) > 1000000 {
		return BipowerResult{}, errors.New("at least two returns required")
	}
	// Validate all returns before computing adjacent products.
	for _, r := range returns {
		if math.IsNaN(r) || math.IsInf(r, 0) {
			return BipowerResult{}, errors.New("return contains NaN or Inf")
		}
	}
	var rv float64
	for _, r := range returns {
		rv += r * r
		if math.IsInf(rv, 0) {
			return BipowerResult{}, errors.New("overflow in RV")
		}
	}
	var bvSum float64
	for i := 1; i < len(returns); i++ {
		prod := math.Abs(returns[i]) * math.Abs(returns[i-1])
		bvSum += prod
		if math.IsInf(bvSum, 0) {
			return BipowerResult{}, errors.New("overflow in BV")
		}
	}
	bv := (math.Pi / 2) * bvSum
	if math.IsInf(bv, 0) {
		return BipowerResult{}, errors.New("BV scaling overflow")
	}
	diff := rv - bv
	excess := 0.0
	if diff > 0 {
		excess = diff
	}
	// Ensure no mutation.

	return BipowerResult{RV: rv, BV: bv, SignedDifference: diff, ExcessPositive: excess}, nil
}

// RealizedVariance returns only the realized variance component.
func RealizedVariance(returns []float64) (float64, error) {
	res, err := RealizedVarianceAndBipower(returns)
	if err != nil {
		return 0, err
	}
	return res.RV, nil
}

// RealizedBipower returns only the realized bipower variation.
func RealizedBipower(returns []float64) (float64, error) {
	res, err := RealizedVarianceAndBipower(returns)
	if err != nil {
		return 0, err
	}
	return res.BV, nil
}

// EqualStepBipower reports unadjusted BV on an explicit equal grid.
// Adjacent microstructure noise may affect BV. No jump test or annualization.
func EqualStepBipower(stamps []int64, step int64, returns []float64) (BipowerResult, error) {
	if step <= 0 || len(stamps) != len(returns) || len(stamps) > 1000000 {
		return BipowerResult{}, errors.New("grid")
	}
	for i := 1; i < len(stamps); i++ {
		if stamps[i] <= stamps[i-1] || stamps[i]-stamps[i-1] != step {
			return BipowerResult{}, errors.New("missing or reordered return")
		}
	}
	return RealizedVarianceAndBipower(returns)
}
