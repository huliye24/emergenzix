package historical

import (
	"errors"
	"math"
)

// PITHistogram holds a fixed-bin histogram for PIT values.
// Counts holds the raw counts per bin.
// Fractions is the empirical probability per bin.
// Expected is the expected count under a uniform distribution.
// SupDiff is the supremum of absolute differences between the empirical and
// uniform cumulative distribution at bin boundaries.
// N is the number of PIT samples.
// Source is a short description of the diagnostic.
//
// All slices are of length equal to the number of bins used.
//
// The function will return an error if input validation fails.
//
// 'u' must contain finite numbers in [0,1].
// 'bins' must be between 2 and 100 inclusive.
// The slice is not mutated.
//
// Bins are half‑open [a,b) except the final bin includes 1.0.
// Compute counts, fractions, expected, supremum difference.
// Reference: Diebold, Gunther & Tay (1998).
//
// The diagnostic is intended for research and does not perform
// any risk checks.
//
// Example usage:
//
//  p, err := historical.ResearchPITHistogram(values, 20)
//  if err != nil { log.Fatal(err) }
//
//  fmt.Println(p.Counts, p.Fractions, p.SupDiff)
//

type PITHistogram struct {
	Counts    []int
	Fractions []float64
	Expected  float64
	SupDiff   float64
	N         int
	Source    string
}

// ResearchPITHistogram computes a fixed‑bin histogram for PIT values u in [0,1].
// It returns the histogram and, on error, a non‑nil error.
func ResearchPITHistogram(u []float64, bins int) (PITHistogram, error) {
	const minBins = 2
	const maxBins = 100
	h := PITHistogram{Source: "fixed-bin PIT histogram"}
	n := len(u)
	if n == 0 {
		return h, errors.New("empty inputs")
	}
	if bins < minBins || bins > maxBins {
		return h, errors.New("bins must be between 2 and 100")
	}
	for _, v := range u {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			return h, errors.New("values must be finite in [0,1]")
		}
	}
	h.N = n
	h.Expected = float64(n) / float64(bins)
	h.Counts = make([]int, bins)
	h.Fractions = make([]float64, bins)
	// Compute bin index using weighted multiplication to avoid floating point
	// boundary issues; add a tiny epsilon to steer values on exact boundaries into
	// the correct bin.
	for _, v := range u {
		idx := int(math.Floor(v*float64(bins) + 1e-12))
		if idx >= bins {
			idx = bins - 1
		}
		h.Counts[idx]++
	}
	for i, c := range h.Counts {
		h.Fractions[i] = float64(c) / float64(n)
	}
	// compute supremum of absolute difference at bin boundaries
	cumulative := 0
	sup := 0.0
	for j := 1; j < bins; j++ {
		cumulative += h.Counts[j-1]
		cdf := float64(cumulative) / float64(n)
		expected := float64(j) / float64(bins)
		diff := math.Abs(cdf - expected)
		if diff > sup {
			sup = diff
		}
	}
	h.SupDiff = sup
	return h, nil
}

// TODO: Extend with additional diagnostics (e.g., KS statistic, moments).
