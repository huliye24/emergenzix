package historical

// ./research_tail_coexceedance.go implements co‑exceedance metrics.

import "math"

// Thresholds define lower and upper bounds for tail exceedance.
type Threshold struct {
	// Lower bound for tail exceedance (must be less than Upper).
	Lower float64
	// Upper bound for tail exceedance.
	Upper float64
}

// CoExStats holds descriptive co‑exceedance statistics for two aligned series.
type CoExStats struct {
	// N is the exact paired denominator, including non-tail observations.
	// Empty input has N=0 and undefined (NaN) joint frequencies.
	N                   int
	JointUpperFrequency float64
	JointLowerFrequency float64
	// Marginal counts
	MarginalUpperX int
	MarginalUpperY int
	MarginalLowerX int
	MarginalLowerY int

	// Joint counts
	JointUpper int
	JointLower int

	// Conditional fractions (0..1). NaN indicates undefined due to zero marginal.
	ConditionalUpperXGivenY float64
	ConditionalUpperYGivenX float64
	ConditionalLowerXGivenY float64
	ConditionalLowerYGivenX float64
}

// TailCoExceedance computes joint‑tail and conditional counts for two aligned
// finite series using explicit thresholds. Input slices must be non‑nil and of
// equal length. No mutation of input data occurs. Returned error signals
// invalid inputs such as length mismatch, NaN values, or invalid thresholds.
const MaxTailCoExceedanceN = 1_000_000

func TailCoExceedance(xs, ys []float64, thX, thY Threshold) (*CoExStats, error) {
	if xs == nil || ys == nil {
		return nil, &ErrInvalidInput{msg: "input slices must be non‑nil"}
	}

	if len(xs) != len(ys) {
		return nil, &ErrInvalidInput{msg: "input slices length mismatch"}
	}
	if len(xs) > MaxTailCoExceedanceN {
		return nil, &ErrInvalidInput{msg: "input length exceeds bounded maximum"}
	}

	if math.IsNaN(thX.Lower) || math.IsInf(thX.Lower, 0) || math.IsNaN(thX.Upper) || math.IsInf(thX.Upper, 0) {
		return nil, &ErrInvalidInput{msg: "threshold X must be finite"}
	}
	if math.IsNaN(thY.Lower) || math.IsInf(thY.Lower, 0) || math.IsNaN(thY.Upper) || math.IsInf(thY.Upper, 0) {
		return nil, &ErrInvalidInput{msg: "threshold Y must be finite"}
	}
	if thX.Lower >= thX.Upper {
		return nil, &ErrInvalidInput{msg: "threshold X lower must be < upper"}
	}
	if thY.Lower >= thY.Upper {
		return nil, &ErrInvalidInput{msg: "threshold Y lower must be < upper"}
	}

	stats := &CoExStats{N: len(xs)}

	for i := 0; i < len(xs); i++ {
		x := xs[i]
		y := ys[i]

		// Reject non-finite values.
		if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
			return nil, &ErrInvalidInput{msg: "series contains non-finite value"}
		}

		// Marginals
		if x >= thX.Upper {
			stats.MarginalUpperX++
		}
		if y >= thY.Upper {
			stats.MarginalUpperY++
		}
		if x <= thX.Lower {
			stats.MarginalLowerX++
		}
		if y <= thY.Lower {
			stats.MarginalLowerY++
		}

		// Joints
		if x >= thX.Upper && y >= thY.Upper {
			stats.JointUpper++
		}
		if x <= thX.Lower && y <= thY.Lower {
			stats.JointLower++
		}
	}

	// Joint frequencies use the entire aligned sample denominator, not a tail marginal.
	stats.JointUpperFrequency = tailCoExFraction(stats.JointUpper, stats.N)
	stats.JointLowerFrequency = tailCoExFraction(stats.JointLower, stats.N)
	// Conditional fractions
	stats.ConditionalUpperXGivenY = tailCoExFraction(stats.JointUpper, stats.MarginalUpperY)
	stats.ConditionalUpperYGivenX = tailCoExFraction(stats.JointUpper, stats.MarginalUpperX)
	stats.ConditionalLowerXGivenY = tailCoExFraction(stats.JointLower, stats.MarginalLowerY)
	stats.ConditionalLowerYGivenX = tailCoExFraction(stats.JointLower, stats.MarginalLowerX)

	return stats, nil
}

// tailCoExFraction returns a/b as float64, or NaN if b==0.
func tailCoExFraction(a, b int) float64 {
	if b == 0 {
		return math.NaN()
	}
	return float64(a) / float64(b)
}

// ErrInvalidInput signals an input validation error.
type ErrInvalidInput struct{ msg string }

func (e *ErrInvalidInput) Error() string { return e.msg }
