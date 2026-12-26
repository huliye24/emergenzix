package historical

import "math"

// Asset represents a single asset observation, with a factor value and an optional label.
// Label may be nil or NaN to indicate missing data.
// Factor is expected to be finite for eligibility.
//
// The fields are intentionally minimal to keep this utility self‑contained and
// free from external dependencies.
type Asset struct {
	Factor float64
	Label  *float64
}

// AuditResult describes the diagnostics of a cross‑sectional evaluation.
// Eligible is the number of assets with valid, finite factor and label
// Valid is identical to Eligible.
// Distinct is the number of distinct factor values among eligible assets.
// Variance is the population variance of the factor values.
// Fit indicates whether the data satisfy the pre‑defined thresholds.
// UnknownValue is math.NaN() when data are insufficient for a meaningful statistic.
//
// This struct is intentionally simple; callers may extend it if needed.
type AuditResult struct {
	Eligible     int
	Valid        int
	Distinct     int
	Variance     float64
	Fit          bool
	UnknownValue float64
}

// EvaluateCrossSection inspects a slice of assets and determines whether they
// provide sufficient coverage for a cross‑sectional ranking or IC estimate.
//
// Parameters
//   - assets: slice of observations
//   - minCount: minimum number of eligible assets required
//   - minVariance: minimum required variance of the factor values
//   - allowTies: if true, factor duplicates are tolerated; otherwise a
//     single distinct value means the audit fails.
func EvaluateCrossSection(assets []Asset, minCount int, minVariance float64, allowTies bool) AuditResult {
	var eligible []float64
	for _, a := range assets {
		if math.IsNaN(a.Factor) {
			continue
		}
		if a.Label == nil || math.IsNaN(*a.Label) {
			continue
		}
		eligible = append(eligible, a.Factor)
	}

	result := AuditResult{
		Eligible:     len(eligible),
		Valid:        len(eligible),
		UnknownValue: math.NaN(),
	}

	if result.Eligible == 0 {
		// No valid data; variance remains NaN and fit is false.
		return result
	}

	// Count distinct values.
	uniq := make(map[float64]struct{})
	for _, v := range eligible {
		uniq[v] = struct{}{}
	}
	result.Distinct = len(uniq)

	// Compute variance.
	mean := 0.0
	for _, v := range eligible {
		mean += v
	}
	mean /= float64(len(eligible))
	varVar := 0.0
	for _, v := range eligible {
		diff := v - mean
		varVar += diff * diff
	}
	varVar /= float64(len(eligible))
	result.Variance = varVar

	// Determine fit.
	fit := true
	if result.Eligible < minCount {
		fit = false
	}
	if varVar < minVariance {
		fit = false
	}
	if !allowTies && result.Distinct <= 1 {
		fit = false
	}
	result.Fit = fit

	return result
}
