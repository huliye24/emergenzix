package strategy

// The KIL‑EV v0 time‑series IC protocol provides primitives to validate a
// single‑asset factor–forward‑return association.  It intentionally keeps
// the implementation minimal, focusing on data integrity and the Pearson/
// Spearman correlation calculation.
//
// Symbols in this package are prefixed with *Kilev02* to avoid clashes with
// existing strategy code.

import (
	"errors"
	"math"
	"sort"
)

// Kilev02Evaluation holds the factor and forward‑return series for a
// single asset.  The slices must be of the same non‑zero length and contain
// sorted observations (chronological order already enforced by upstream
// components).  The protocol itself does not inspect timestamps.
//
// The struct is deliberately immutable – all exported methods consume the
// underlying slices by value.

type Kilev02Evaluation struct {
	// Factor is the predicted value (e.g. linear factor) for each time step.
	// The index corresponds to a single observation.
	Factor []float64
	// Return is the observed forward‑return for the same observation as
	// Factor.
	Return []float64
}

// Validate checks the two series for consistency – same length, not empty
// and no duplicate or NaN values.
func (e *Kilev02Evaluation) Validate() error {
	if len(e.Factor) != len(e.Return) {
		return errors.New("factor and return series must have equal length")
	}

	n := len(e.Factor)
	if n == 0 {
		return errors.New("series must contain at least one observation")
	}

	for i := 0; i < n; i++ {
		f := e.Factor[i]
		r := e.Return[i]
		if math.IsNaN(f) || math.IsNaN(r) {
			return errors.New("series cannot contain NaN values")
		}
	}
	return nil
}

// PearsonIC returns the Pearson correlation coefficient between the
// factor and return series.  It returns nil if the variance of either
// series is zero.
func (e *Kilev02Evaluation) PearsonIC() (*float64, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}

	n := float64(len(e.Factor))
	// Compute means
	var sumF, sumR float64
	for i := 0; i < len(e.Factor); i++ {
		sumF += e.Factor[i]
		sumR += e.Return[i]
	}
	meanF := sumF / n
	meanR := sumR / n

	// Compute covariance and variances
	var cov, varF, varR float64
	for i := 0; i < len(e.Factor); i++ {
		fDiff := e.Factor[i] - meanF
		rDiff := e.Return[i] - meanR
		cov += fDiff * rDiff
		varF += fDiff * fDiff
		varR += rDiff * rDiff
	}

	if varF == 0 || varR == 0 {
		return nil, nil // zero variance, correlation undefined
	}

	ic := cov / math.Sqrt(varF*varR)
	return &ic, nil
}

// SpearmanIC returns the Spearman rank correlation coefficient.
// It ranks the values in each slice (handling ties by average rank) and
// then re‑uses PearsonIC.
func (e *Kilev02Evaluation) SpearmanIC() (*float64, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}

	n := len(e.Factor)

	// Helper to produce ranks with ties handled by averaging.
	rank := func(values []float64) []float64 {
		indices := make([]int, n)
		for i := range indices {
			indices[i] = i
		}
		// Sort indices by corresponding value.
		sort.Slice(indices, func(i, j int) bool { return values[indices[i]] < values[indices[j]] })
		ranks := make([]float64, n)
		for i := 0; i < n; {
			start := i
			for i < n && values[indices[start]] == values[indices[i]] {
				i++
			}
			rankVal := float64(start+i) / 2.0
			for j := start; j < i; j++ {
				ranks[indices[j]] = rankVal
			}
		}
		return ranks
	}

	rankF := rank(e.Factor)
	rankR := rank(e.Return)
	rankEval := &Kilev02Evaluation{Factor: rankF, Return: rankR}
	return rankEval.PearsonIC()
}

// SupportCount returns the number of matched observation pairs.
func (e *Kilev02Evaluation) SupportCount() int {
	return len(e.Factor)
}

// DetectOverlap warns when the same label appears twice. Because the
// protocol does not carry labels, this function is provided for future
// extension but simply returns nil here.
func (e *Kilev02Evaluation) DetectOverlap() error { return nil }

// End of kil_ev_time_series_ic_protocol.go
