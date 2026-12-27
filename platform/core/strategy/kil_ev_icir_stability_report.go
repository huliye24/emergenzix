package strategy

import "math"

// KILEV03ICReport holds the result of a KILEV03 ICIR stability report.
// Known indicates whether a meaningful report could be generated.
// For known reports, Mean is the arithmetic mean of observations,
// Std is the sample standard deviation, and ICIR is the ratio mean/std
// (nonannualized). Count is the number of observations processed.
// PosFrac, NegFrac, and TieFrac are the fractions of positive, negative
// and zero observations respectively (non-NaN, finite values).
// For unknown reports, all numeric fields are zero.
//
// The function intentionally treats any non-finite value (NaN, +Inf, -Inf)
// as an unknown report.
//
// All computations assume the observations slice is already ordered
// and contains only valid IC values. Ordering is not leveraged.
// The implementation follows sample standard deviation.

type KILEV03ICReport struct {
	Known   bool
	Count   int
	Mean    float64
	Std     float64
	ICIR    float64
	PosFrac float64
	NegFrac float64
	TieFrac float64
}

// KILEV03ComputeICIR computes IC, mean, std, and ICIR from a slice of float64.
// Observations may contain any number of values. If the slice contains
// fewer than two finite, non-NaN values, the report is marked Unknown.
func KILEV03ComputeICIR(observations []float64) KILEV03ICReport {
	var count int
	var sum, mean, sqDiffSum float64
	var pos, neg, tie int

	// First pass: filter invalid values and compute sum
	for _, v := range observations {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return KILEV03ICReport{Known: false}
		}
		count++
		sum += v
		// fractions
		switch {
		case v > 0:
			pos++
		case v < 0:
			neg++
		case v == 0:
			tie++
		}
	}

	if count < 2 {
		return KILEV03ICReport{Known: false}
	}

	mean = sum / float64(count)
	// second pass for variance
	for _, v := range observations {
		diff := v - mean
		sqDiffSum += diff * diff
	}
	std := math.Sqrt(sqDiffSum / float64(count-1))
	icir := mean / std

	report := KILEV03ICReport{
		Known:   true,
		Count:   count,
		Mean:    mean,
		Std:     std,
		ICIR:    icir,
		PosFrac: float64(pos) / float64(count),
		NegFrac: float64(neg) / float64(count),
		TieFrac: float64(tie) / float64(count),
	}
	if std == 0 {
		report.Known = false
	}
	return report
}
