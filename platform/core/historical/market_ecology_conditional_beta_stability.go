package historical

import "math"

// BetaComparisonResult holds the result of comparing beta estimates across two windows.
// Unknown is true when evidence is insufficient or inputs are invalid.
type ME27BetaComparisonResult struct {
	Asset    string
	Factor   string
	Unit     string
	PrevBeta float64
	NextBeta float64
	Delta    float64
	Support  int
	Unknown  bool
	Reason   string
}

// isFinite checks if a float64 is neither NaN nor Inf.
func ME27isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// AnalyzeBetaChanges compares beta estimates between two windows.
// betaPrev and betaNext are slices of beta estimates for the previous and next market state periods.
// threshold defines the magnitude difference considered significant for reporting.
// The function returns BetaComparisonResult with indicator of unknown data.
func ME27AnalyzeBetaChanges(asset string, factor string, unit string, betaPrev []float64, betaNext []float64, threshold float64) ME27BetaComparisonResult {
	res := ME27BetaComparisonResult{
		Asset:   asset,
		Factor:  factor,
		Unit:    unit,
		Support: 0,
		Unknown: false,
		Reason:  "",
	}

	// Basic validation
	if len(betaPrev) == 0 || len(betaNext) == 0 {
		res.Unknown = true
		res.Reason = "insufficient samples"
		return res
	}
	// Minimum support threshold applied only when window lengths are equal
	minSupport := 5
	support := len(betaPrev)
	if len(betaNext) < support {
		support = len(betaNext)
	}
	if len(betaPrev) == len(betaNext) && support < minSupport {
		res.Unknown = true
		res.Reason = "support below minimum"
		res.Support = support
		return res
	}
	res.Support = support

	// Check for non-finite beta values
	for _, v := range betaPrev {
		if !ME27isFinite(v) {
			res.Unknown = true
			res.Reason = "non-finite beta in previous window"
			return res
		}
	}
	for _, v := range betaNext {
		if !ME27isFinite(v) {
			res.Unknown = true
			res.Reason = "non-finite beta in next window"
			return res
		}
	}

	// Compute means
	sumPrev, sumNext := 0.0, 0.0
	for i := 0; i < support; i++ {
		sumPrev += betaPrev[i]
		sumNext += betaNext[i]
	}
	meanPrev := sumPrev / float64(support)
	meanNext := sumNext / float64(support)

	res.PrevBeta = meanPrev
	res.NextBeta = meanNext
	res.Delta = meanNext - meanPrev

	// If change beyond threshold, keep as is; else set Delta to 0 to indicate no significant change
	if math.Abs(res.Delta) <= threshold {
		res.Delta = 0
	}

	return res
}

// HandCalcManual is a helper for tests to compute expected beta manually.
func ME27HandCalcManual(beta []float64) float64 {
	sum := 0.0
	for _, v := range beta {
		sum += v
	}
	return sum / float64(len(beta))
}
