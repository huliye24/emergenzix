package historical

import (
	"errors"
	"math"
)

// ResidualACF computes the sample autocorrelation function (ACF) for a
// finite, equally‑spaced, finite ordered slice of floats. The input slice
// represents residuals from a time‑series or any other sequential
// observations. The function returns the sample size, a slice containing
// the lags (from 0 to maxLag inclusive), and a slice of the corresponding
// autocorrelation values.
//
// The computation follows the unbiased (but not necessarily
// consistent) estimator: r_k = sum_{t=k}^{n-1}[(x_t-μ)(x_{t-k}-μ)] /
// sum_{t=0}^{n-1}(x_t-μ)^2, where μ is the sample mean. When the series
// is constant (denominator zero) the function returns an error – the ACF
// is undefined.
//
// The function validates the constraints described in the task:
//   * n must be >= 2.
//   * 0 <= maxLag < n.
//   * All intermediate values must be finite; any NaN or Inf results in an
//     error.
//   * The algorithm performs at most n*(maxLag+1) arithmetic ops, safe
//     for 64‑bit integer ranges.  No mutation of the input slice takes
//     place.
func T900x167ResidualACF(xs []float64, maxLag int) (int, []int, []float64, error) {
	n := len(xs)
	if n < 2 {
		return 0, nil, nil, errors.New("series too short: requires at least two observations")
	}
	if maxLag < 0 || maxLag >= n {
		return 0, nil, nil, errors.New("invalid maxLag: must satisfy 0 <= maxLag < n")
	}

	// Compute mean.
	var sum float64
	for _, v := range xs {
		if !T900x167isFinite(v) {
			return 0, nil, nil, errors.New("input contains non‑finite value")
		}
		sum += v
	}
	mean := sum / float64(n)

	// Compute deviations and denominator.
	dev := make([]float64, n)
	var denom float64
	for i, v := range xs {
		d := v - mean
		dev[i] = d
		sq := d * d
		if !T900x167isFinite(sq) {
			return 0, nil, nil, errors.New("denominator overflow or non‑finite")
		}
		denom += sq
	}
	if denom == 0 {
		return 0, nil, nil, errors.New("constant series: autocorrelation undefined")
	}

	lags := make([]int, maxLag+1)
	acf := make([]float64, maxLag+1)
	for k := 0; k <= maxLag; k++ {
		var num float64
		for t := k; t < n; t++ {
			num += dev[t] * dev[t-k]
		}
		val := num / denom
		if !T900x167isFinite(val) {
			return 0, nil, nil, errors.New("non‑finite autocorrelation value")
		}
		lags[k] = k
		acf[k] = val
	}

	return n, lags, acf, nil
}

// isFinite reports whether v is a finite float64.
func T900x167isFinite(v float64) bool {
	return !math.IsInf(v, 0) && !math.IsNaN(v)
}
