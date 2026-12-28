package strategy

import (
	"fmt"
	"math"
)

// T900x332RiskParityWeights computes long-only equal risk contributions on a
// bounded, strictly positive-definite covariance matrix. It is an offline
// numerical diagnostic, not a portfolio allocation instruction.
func T900x332RiskParityWeights(cov [][]float64) ([]float64, error) {
	a, _, err := c017Normalize(cov)
	if err != nil {
		return nil, err
	}
	n := len(a)
	target := 1 / float64(n)
	x := make([]float64, n)
	for i := range x {
		x[i] = math.Sqrt(target / a[i][i])
	}
	for iteration := 0; iteration < 2000; iteration++ {
		for i := range x {
			b := 0.0
			for j := range x {
				if j != i {
					b += a[i][j] * x[j]
				}
			}
			root := math.Hypot(b, 2*math.Sqrt(a[i][i]*target))
			if b >= 0 {
				x[i] = 2 * target / (root + b)
			} else {
				x[i] = (root - b) / (2 * a[i][i])
			}
			if !c017Finite(x[i]) || x[i] <= 0 {
				return nil, fmt.Errorf("invalid coordinate")
			}
		}
		sum := 0.0
		for _, v := range x {
			sum += v
		}
		if !c017Finite(sum) || sum <= 0 {
			return nil, fmt.Errorf("invalid normalization")
		}
		w := make([]float64, n)
		for i := range x {
			w[i] = x[i] / sum
		}
		_, shares, e := c017Risk(a, w)
		if e != nil {
			continue
		}
		good := true
		for i := range shares {
			if math.Abs(shares[i]-target) > 1e-9 {
				good = false
				break
			}
		}
		if good {
			return w, nil
		}
	}
	return nil, fmt.Errorf("risk parity failed bounded convergence")
}

func c017Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// Whole matrix validation and a bounded Cholesky factorization precede any
// optimization. Scale by the maximum diagonal to bound arithmetic, and
// reject nearly singular pivots rather than regularizing unknown risk.
func c017Normalize(cov [][]float64) ([][]float64, float64, error) {
	n := len(cov)
	if n < 2 || n > 64 {
		return nil, 0, fmt.Errorf("invalid asset count")
	}
	scale := 0.0
	for i, row := range cov {
		if len(row) != n {
			return nil, 0, fmt.Errorf("missing asset row")
		}
		for _, v := range row {
			if !c017Finite(v) || math.Abs(v) > 1e12 {
				return nil, 0, fmt.Errorf("invalid covariance")
			}
		}
		if row[i] < 1e-12 {
			return nil, 0, fmt.Errorf("invalid variance")
		}
		scale = math.Max(scale, row[i])
	}
	a := make([][]float64, n)
	l := make([][]float64, n)
	for i := range a {
		a[i] = make([]float64, n)
		l[i] = make([]float64, n)
		for j := range a[i] {
			if cov[i][j] != cov[j][i] {
				return nil, 0, fmt.Errorf("asymmetric covariance")
			}
			a[i][j] = cov[i][j] / scale
		}
		if a[i][i] < 1e-10 {
			return nil, 0, fmt.Errorf("extreme relative risk")
		}
	}
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			v := a[i][j]
			for k := 0; k < j; k++ {
				v -= l[i][k] * l[j][k]
			}
			if !c017Finite(v) {
				return nil, 0, fmt.Errorf("invalid factor")
			}
			if i == j {
				if v < 1e-10 {
					return nil, 0, fmt.Errorf("nonpositive or degenerate covariance")
				}
				l[i][j] = math.Sqrt(v)
			} else {
				l[i][j] = v / l[j][j]
			}
		}
	}
	return a, scale, nil
}

func c017Risk(a [][]float64, w []float64) (float64, []float64, error) {
	n := len(w)
	rc := make([]float64, n)
	var v float64
	for i := range w {
		if !c017Finite(w[i]) || w[i] <= 0 {
			return 0, nil, fmt.Errorf("invalid weight")
		}
		m := 0.0
		for j := range w {
			m += a[i][j] * w[j]
		}
		rc[i] = w[i] * m
		v += rc[i]
	}
	if !c017Finite(v) || v <= 0 {
		return 0, nil, fmt.Errorf("invalid portfolio variance")
	}
	for i := range rc {
		rc[i] /= v
		if !c017Finite(rc[i]) {
			return 0, nil, fmt.Errorf("invalid risk fraction")
		}
	}
	return v, rc, nil
}

type C017Plan struct {
	Scope, Dataset, Version, Source, Unit string
	AsOf, AvailableAt, FrozenAt           int64
	Assets                                []string
	Covariance                            [][]float64
}
type C017Arm struct {
	Weights, RiskFractions     []float64
	Variance, MaxRiskDeviation float64
}
type C017Report struct {
	Assets                 []string
	Expected, Known        int
	EqualRisk, EqualWeight C017Arm
	Source, Economics      string
	ActualVerified         bool
}

// Compare two portfolios on exactly one caller-supplied frozen covariance.
// This is a covariance-only comparison; no observed returns, execution costs,
// or historical tail metrics are available or assumed.
func C017Compare(p C017Plan) (C017Report, error) {
	var z C017Report
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "RETURN_COVARIANCE" || p.AsOf <= 0 || p.AvailableAt < p.AsOf || p.FrozenAt < p.AvailableAt || len(p.Assets) < 2 || len(p.Assets) > 64 || len(p.Assets) != len(p.Covariance) {
		return z, fmt.Errorf("invalid frozen plan")
	}
	for _, s := range []string{p.Dataset, p.Version, p.Source} {
		if len(s) < 1 || len(s) > 128 {
			return z, fmt.Errorf("invalid provenance")
		}
	}
	seen := map[string]bool{}
	for _, s := range p.Assets {
		if len(s) < 1 || len(s) > 128 || seen[s] {
			return z, fmt.Errorf("missing or duplicate asset")
		}
		seen[s] = true
	}
	a, scale, e := c017Normalize(p.Covariance)
	if e != nil {
		return z, e
	}
	w, e := T900x332RiskParityWeights(p.Covariance)
	if e != nil {
		return z, e
	}
	n := len(w)
	equal := make([]float64, n)
	for i := range equal {
		equal[i] = 1 / float64(n)
	}
	arm := func(w []float64) (C017Arm, error) {
		v, r, e := c017Risk(a, w)
		if e != nil {
			return C017Arm{}, e
		}
		out := C017Arm{Weights: w, RiskFractions: r, Variance: v * scale}
		if !c017Finite(out.Variance) || out.Variance <= 0 {
			return C017Arm{}, fmt.Errorf("invalid rescaled risk")
		}
		for _, x := range r {
			out.MaxRiskDeviation = math.Max(out.MaxRiskDeviation, math.Abs(x-1/float64(n)))
		}
		return out, nil
	}
	er, e := arm(w)
	if e != nil {
		return z, e
	}
	ew, e := arm(equal)
	if e != nil {
		return z, e
	}
	return C017Report{Assets: append([]string(nil), p.Assets...), Expected: n, Known: n, EqualRisk: er, EqualWeight: ew, Source: "CALLER_SYNTHETIC_UNVERIFIED", Economics: "COVARIANCE_ONLY_NO_REALIZED_RETURN_COST_DRAWDOWN_OR_LEFT_TAIL"}, nil
}
