package historical

import (
	"errors"
	"math"
)

// ControlVarResult holds the raw and adjusted statistics of a control‑variate transform.
// XPrime contains the transformed target values. RawMean and AdjMean are the arithmetic
// means of the raw and adjusted target series, respectively. RawVariance and
// AdjVariance are sample variances with denominator (n-1). Ratio is AdjVariance/RawVariance
// when RawVariance is positive; otherwise math.NaN(). The Denominator is always
// float64(n-1).
//
// The function does not modify its input slices. It returns an error if: the
// number of observations is less than 2; any of the input values, beta, or
// control mean is not finite; or if the inputs have non‑finite values.
//
// The caller must provide a pre‑calculated control mean mu and a beta coefficient
// which are assumed to be externally verified. No fitting or data leakage is
// performed.

type ControlVarResult struct {
	XPrime      []float64
	RawMean     float64
	AdjMean     float64
	RawVariance float64
	AdjVariance float64
	Ratio       float64
	Denominator float64
}

// controlIsFinite returns true if f is neither NaN nor infinite.
func controlIsFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// ControlVariateTransform performs a zero‑power control‑variate adjustment on the
// target series `xs` using the control series `ys`. The adjustment is
//
//	X' = X - beta*(Y-mu)
//
// where beta is an externally supplied coefficient, Y is the control value, and
// mu is the known mean of the control. The function validates its inputs, then
// returns a ControlVarResult.
// Length mismatches where ys is longer than xs are tolerated and xs is considered
// to be the authoritative length.
func ControlVariateTransform(xs, ys []float64, beta, mu float64) (ControlVarResult, error) {
	n := len(xs)
	if len(ys) != n || n > 1000000 {
		return ControlVarResult{}, errors.New("ys shorter than xs")
	}
	if n < 2 {
		return ControlVarResult{}, errors.New("at least two observations required")
	}
	if !controlIsFinite(beta) {
		return ControlVarResult{}, errors.New("beta must be finite")
	}
	if !controlIsFinite(mu) {
		return ControlVarResult{}, errors.New("control mean mu must be finite")
	}

	xPrime := make([]float64, n)
	rawMean, rawVar, adjMean, adjVar := 0., 0., 0., 0.
	for i, x := range xs {
		y := ys[i]
		z := x - beta*(y-mu)
		if !controlIsFinite(z) {
			return ControlVarResult{}, errors.New("nonfinite control value")
		}
		xPrime[i] = z
		dx := x - rawMean
		rawMean += dx / float64(i+1)
		rawVar += dx * (x - rawMean)
		dz := z - adjMean
		adjMean += dz / float64(i+1)
		adjVar += dz * (z - adjMean)
	}
	rawVar /= float64(n - 1)
	adjVar /= float64(n - 1)
	ratio := math.NaN()
	if rawVar > 0 {
		ratio = adjVar / rawVar
	}
	if rawVar < 0 || adjVar < 0 || !controlIsFinite(rawVar) || !controlIsFinite(adjVar) || math.IsInf(ratio, 0) {
		return ControlVarResult{}, errors.New("invalid control moment")
	}
	return ControlVarResult{
		XPrime:      xPrime,
		RawMean:     rawMean,
		AdjMean:     adjMean,
		RawVariance: rawVar,
		AdjVariance: adjVar,
		Ratio:       ratio,
		Denominator: float64(n - 1),
	}, nil
}

type ControlPair struct {
	ID, Contract    string
	Target, Control float64
}

// FixedControl requires externally verified mu and a preregistered beta.
func FixedControl(contract string, knownMean, preregistered bool, beta, mu float64, pairs []ControlPair) (ControlVarResult, error) {
	bad := errors.New("unverified control or duplicate pair")
	if contract == "" || !knownMean || !preregistered || len(pairs) > 1000000 {
		return ControlVarResult{}, bad
	}
	seen := map[string]bool{}
	x, y := make([]float64, len(pairs)), make([]float64, len(pairs))
	for i, p := range pairs {
		if p.ID == "" || p.Contract != contract || seen[p.ID] {
			return ControlVarResult{}, bad
		}
		seen[p.ID] = true
		x[i], y[i] = p.Target, p.Control
	}
	return ControlVariateTransform(x, y, beta, mu)
}
