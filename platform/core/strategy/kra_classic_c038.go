package strategy

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

const C038MaxAssets = 6
const C038MaxRows = 4096

func c038Rat(x float64) *big.Rat { return new(big.Rat).SetFloat64(x) }
func c038Finite(x float64) bool  { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func c038Copy(a [][]*big.Rat) [][]*big.Rat {
	r := make([][]*big.Rat, len(a))
	for i := range a {
		r[i] = make([]*big.Rat, len(a[i]))
		for j := range a[i] {
			r[i][j] = new(big.Rat).Set(a[i][j])
		}
	}
	return r
}
func c038Solve(a [][]*big.Rat, b []*big.Rat) ([]*big.Rat, bool) {
	n := len(a)
	m := c038Copy(a)
	v := make([]*big.Rat, n)
	for i := range b {
		v[i] = new(big.Rat).Set(b[i])
	}
	for i := 0; i < n; i++ {
		p := i
		for j := i + 1; j < n; j++ {
			if new(big.Rat).Abs(m[j][i]).Cmp(new(big.Rat).Abs(m[p][i])) > 0 {
				p = j
			}
		}
		if m[p][i].Sign() == 0 {
			return nil, false
		}
		m[i], m[p] = m[p], m[i]
		v[i], v[p] = v[p], v[i]
		d := new(big.Rat).Set(m[i][i])
		for j := i; j < n; j++ {
			m[i][j].Quo(m[i][j], d)
		}
		v[i].Quo(v[i], d)
		for k := 0; k < n; k++ {
			if k == i {
				continue
			}
			f := new(big.Rat).Set(m[k][i])
			for j := i; j < n; j++ {
				m[k][j].Sub(m[k][j], new(big.Rat).Mul(f, m[i][j]))
			}
			v[k].Sub(v[k], new(big.Rat).Mul(f, v[i]))
		}
	}
	return v, true
}

// Exact symmetric positive-definite Schur pivots; reject a pivot smaller than
// max diagonal * 1e-12. This is an explicit conservative conditioning gate,
// not a condition number estimate. Never regularize or invent covariance.
func c038SPD(a [][]*big.Rat) bool {
	m := c038Copy(a)
	max := new(big.Rat)
	for i := range m {
		if m[i][i].Cmp(max) > 0 {
			max.Set(m[i][i])
		}
		for j := range m {
			if m[i][j].Cmp(m[j][i]) != 0 {
				return false
			}
		}
	}
	if max.Sign() <= 0 {
		return false
	}
	tol := new(big.Rat).Mul(max, big.NewRat(1, 1000000000000))
	for i := range m {
		p := m[i][i]
		if p.Cmp(tol) < 0 || p.Sign() <= 0 {
			return false
		}
		for j := i + 1; j < len(m); j++ {
			for k := i + 1; k < len(m); k++ {
				m[j][k].Sub(m[j][k], new(big.Rat).Quo(new(big.Rat).Mul(m[j][i], m[i][k]), p))
			}
		}
	}
	return true
}
func c038Var(a [][]*big.Rat, w []*big.Rat) *big.Rat {
	r := new(big.Rat)
	for i := range w {
		for j := range w {
			r.Add(r, new(big.Rat).Mul(new(big.Rat).Mul(w[i], a[i][j]), w[j]))
		}
	}
	return r
}
func c038Bounds(n int, lower, upper []float64) ([]*big.Rat, []*big.Rat, bool) {
	if n < 1 || n > C038MaxAssets || (lower != nil && len(lower) != n) || (upper != nil && len(upper) != n) {
		return nil, nil, false
	}
	l, u := make([]*big.Rat, n), make([]*big.Rat, n)
	sl, su := new(big.Rat), new(big.Rat)
	for i := 0; i < n; i++ {
		a, b := 0., 1.
		if lower != nil {
			a = lower[i]
		}
		if upper != nil {
			b = upper[i]
		}
		if !c038Finite(a) || !c038Finite(b) || a < 0 || b > 1 || a > b {
			return nil, nil, false
		}
		l[i], u[i] = c038Rat(a), c038Rat(b)
		sl.Add(sl, l[i])
		su.Add(su, u[i])
	}
	one := big.NewRat(1, 1)
	return l, u, sl.Cmp(one) <= 0 && su.Cmp(one) >= 0
}
func c038Min(a [][]*big.Rat, l, u []*big.Rat) ([]*big.Rat, bool) {
	n := len(a)
	if !c038SPD(a) {
		return nil, false
	}
	var best []*big.Rat
	var bestVar *big.Rat
	faces := 1
	for i := 0; i < n; i++ {
		faces *= 3
	}
	for f := 0; f < faces; f++ {
		code := f
		w := make([]*big.Rat, n)
		free := []int{}
		remain := big.NewRat(1, 1)
		for i := 0; i < n; i++ {
			state := code % 3
			code /= 3
			switch state {
			case 0:
				free = append(free, i)
			case 1:
				w[i] = new(big.Rat).Set(l[i])
			case 2:
				w[i] = new(big.Rat).Set(u[i])
			}
			if w[i] != nil {
				remain.Sub(remain, w[i])
			}
		}
		if len(free) == 0 {
			if remain.Sign() != 0 {
				continue
			}
		} else {
			m := len(free) + 1
			mat := make([][]*big.Rat, m)
			rhs := make([]*big.Rat, m)
			for i := 0; i < m; i++ {
				mat[i] = make([]*big.Rat, m)
				for j := 0; j < m; j++ {
					mat[i][j] = new(big.Rat)
				}
				rhs[i] = new(big.Rat)
			}
			for i, k := range free {
				for j, h := range free {
					mat[i][j].Set(a[k][h])
				}
				mat[i][m-1].SetInt64(1)
				mat[m-1][i].SetInt64(1)
				for j := range w {
					if w[j] != nil {
						rhs[i].Sub(rhs[i], new(big.Rat).Mul(a[k][j], w[j]))
					}
				}
			}
			rhs[m-1].Set(remain)
			sol, ok := c038Solve(mat, rhs)
			if !ok {
				continue
			}
			for i, k := range free {
				w[k] = sol[i]
			}
		}
		valid := true
		for i := range w {
			if w[i].Cmp(l[i]) < 0 || w[i].Cmp(u[i]) > 0 {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		v := c038Var(a, w)
		if bestVar == nil || v.Cmp(bestVar) < 0 {
			best, bestVar = w, v
		}
	}
	return best, best != nil
}
func c038Matrix(x [][]float64) ([][]*big.Rat, bool) {
	n := len(x)
	if n < 1 || n > C038MaxAssets {
		return nil, false
	}
	a := make([][]*big.Rat, n)
	for i := range x {
		if len(x[i]) != n {
			return nil, false
		}
		a[i] = make([]*big.Rat, n)
		for j, v := range x[i] {
			if !c038Finite(v) {
				return nil, false
			}
			a[i][j] = c038Rat(v)
		}
	}
	return a, true
}
func c038Weights(w []*big.Rat) ([]float64, []string) {
	x := make([]float64, len(w))
	s := make([]string, len(w))
	for i := range w {
		x[i], _ = w[i].Float64()
		s[i] = w[i].RatString()
	}
	return x, s
}

// T900x351MinVariance is a bounded long-only synthetic solver. Nil bounds
// mean [0,1]; it enumerates each face of the box/simplex (3^n, n<=6) and solves
// the equality-constrained quadratic exactly. No execution/allocation advice.
func T900x351MinVariance(cov [][]float64, lower, upper []float64) ([]float64, error) {
	a, ok := c038Matrix(cov)
	if !ok {
		return nil, errors.New("invalid C038 covariance")
	}
	l, u, ok := c038Bounds(len(a), lower, upper)
	if !ok {
		return nil, errors.New("invalid C038 long-only bounds")
	}
	w, ok := c038Min(a, l, u)
	if !ok {
		return nil, errors.New("C038 ill-conditioned covariance or infeasible bounds")
	}
	v, _ := c038Weights(w)
	return v, nil
}

type C038Plan struct {
	Scope, DatasetVersion, Source, Venue, Unit    string
	Assets                                        []string
	FrozenAt, TrainStart, Step, EvalStart, Cutoff int64
	TrainCount, EvalCount                         int
	Lower, Upper, RiskParityWeights               []float64
}
type C038Row struct {
	DatasetVersion, Source, Venue, Unit string
	Start, End, AvailableAt             int64
	Known                               bool
	AssetOrder                          []string
	Returns                             []float64
}
type C038Report struct {
	Status, EconomicStatus                                                           string
	ExpectedTrain, ExpectedEval, ObservedTrain, ObservedEval                         int
	Weights, RiskParityWeights                                                       []float64
	ExactWeights                                                                     []string
	TrainVariance, TrainRiskParityVariance, EvalVolatility, EvalRiskParityVolatility float64
	Defined                                                                          bool
}

func c038ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c038Cov(rows [][]float64, n int) [][]*big.Rat {
	count := int64(len(rows))
	sum := make([]*big.Rat, n)
	a := make([][]*big.Rat, n)
	for i := 0; i < n; i++ {
		sum[i] = new(big.Rat)
		a[i] = make([]*big.Rat, n)
		for j := range a[i] {
			a[i][j] = new(big.Rat)
		}
	}
	for _, row := range rows {
		v := make([]*big.Rat, n)
		for i, x := range row {
			v[i] = c038Rat(x)
			sum[i].Add(sum[i], v[i])
		}
		for i := range v {
			for j := range v {
				a[i][j].Add(a[i][j], new(big.Rat).Mul(v[i], v[j]))
			}
		}
	}
	for i := range a {
		for j := range a[i] {
			a[i][j].Sub(new(big.Rat).Mul(a[i][j], big.NewRat(count, 1)), new(big.Rat).Mul(sum[i], sum[j]))
			a[i][j].Quo(a[i][j], big.NewRat(count*(count-1), 1))
		}
	}
	return a
}
func c038Display(q *big.Rat, sqrt bool) (float64, bool) {
	var v float64
	if sqrt {
		if q.Sign() < 0 {
			return 0, false
		}
		f := new(big.Float).SetPrec(256).SetRat(q)
		f.Sqrt(f)
		v, _ = f.Float64()
	} else {
		v, _ = q.Float64()
	}
	return v, c038Finite(v) && (v != 0 || q.Sign() == 0)
}

// Frozen covariance and OOS volatility only. Risk-parity comparison weights
// are caller-declared, frozen and checked for equal positive risk contributions
// on training covariance; neither model is tuned on evaluation. Fixed full
// windows, receipt availability and exact same units; no actual market identity
// authentication. Without actual fills/exits, cost and net economics UNKNOWN.
func C038FrozenStudy(p C038Plan, train, eval []C038Row) (C038Report, error) {
	bad := func() (C038Report, error) {
		return C038Report{Status: "INVALID"}, errors.New("invalid C038 frozen study")
	}
	n := len(p.Assets)
	l, u, ok := c038Bounds(n, p.Lower, p.Upper)
	if !ok || p.Scope != "SYNTHETIC_OFFLINE" || p.Unit != "NONLEVERAGED_DECIMAL_RETURN" || !c038ID(p.DatasetVersion) || !c038ID(p.Source) || !c038ID(p.Venue) || p.TrainStart <= 0 || p.Step <= 0 || p.TrainCount < 2 || p.TrainCount > C038MaxRows || p.EvalCount < 2 || p.EvalCount > C038MaxRows || p.FrozenAt < p.TrainStart || p.EvalStart < p.FrozenAt || p.Cutoff < p.EvalStart || int64(p.TrainCount) > (math.MaxInt64-p.TrainStart)/p.Step || int64(p.EvalCount) > (math.MaxInt64-p.EvalStart)/p.Step || p.TrainStart+int64(p.TrainCount)*p.Step > p.FrozenAt || len(p.RiskParityWeights) != n {
		return bad()
	}
	seen := map[string]bool{}
	for _, s := range p.Assets {
		if !c038ID(s) || seen[s] {
			return bad()
		}
		seen[s] = true
	}
	r := C038Report{Status: "UNKNOWN_INCOMPLETE_WINDOWS", EconomicStatus: "UNKNOWN_NO_EXECUTION_OR_EXIT_EVIDENCE", ExpectedTrain: p.TrainCount, ExpectedEval: p.EvalCount}
	collect := func(rows []C038Row, start, cutoff int64, count int) ([][]float64, bool) {
		if len(rows) > count {
			return nil, false
		}
		v := [][]float64{}
		previous := int64(-1)
		for _, x := range rows {
			if x.DatasetVersion != p.DatasetVersion || x.Source != p.Source || x.Venue != p.Venue || x.Unit != p.Unit || len(x.AssetOrder) != n || x.Start < start || x.Start >= start+int64(count)*p.Step || (x.Start-start)%p.Step != 0 || x.Start <= previous || x.End != x.Start+p.Step {
				return nil, false
			}
			previous = x.Start
			for j, s := range x.AssetOrder {
				if s != p.Assets[j] {
					return nil, false
				}
			}
			if !x.Known {
				if x.AvailableAt != 0 || len(x.Returns) != 0 {
					return nil, false
				}
				continue
			}
			if x.AvailableAt < x.End {
				return nil, false
			}
			if x.AvailableAt > cutoff {
				continue
			}
			if len(x.Returns) != n {
				return nil, false
			}
			for _, z := range x.Returns {
				if !c038Finite(z) || z < -1 {
					return nil, false
				}
			}
			v = append(v, x.Returns)
		}
		return v, true
	}
	tr, ok := collect(train, p.TrainStart, p.FrozenAt, p.TrainCount)
	if !ok {
		return bad()
	}
	ev, ok := collect(eval, p.EvalStart, p.Cutoff, p.EvalCount)
	if !ok {
		return bad()
	}
	r.ObservedTrain, r.ObservedEval = len(tr), len(ev)
	if len(tr) != p.TrainCount || len(ev) != p.EvalCount {
		return r, nil
	}
	a := c038Cov(tr, n)
	w, ok := c038Min(a, l, u)
	if !ok {
		r.Status = "UNKNOWN_ILL_CONDITIONED_TRAINING"
		return r, nil
	}
	rw := make([]*big.Rat, n)
	sum := new(big.Rat)
	for i, v := range p.RiskParityWeights {
		if !c038Finite(v) || v <= 0 || v > 1 {
			return bad()
		}
		rw[i] = c038Rat(v)
		sum.Add(sum, rw[i])
	}
	if new(big.Rat).Abs(new(big.Rat).Sub(sum, big.NewRat(1, 1))).Cmp(big.NewRat(1, 1000000000000)) > 0 {
		return bad()
	}
	for i := range rw {
		rw[i].Quo(rw[i], sum)
		if rw[i].Cmp(l[i]) < 0 || rw[i].Cmp(u[i]) > 0 {
			return bad()
		}
	}
	rv := c038Var(a, rw)
	if rv.Sign() <= 0 {
		return bad()
	}
	for i := range rw {
		m := new(big.Rat)
		for j := range rw {
			m.Add(m, new(big.Rat).Mul(a[i][j], rw[j]))
		}
		m.Mul(m, rw[i])
		if m.Sign() <= 0 || new(big.Rat).Abs(new(big.Rat).Sub(new(big.Rat).Quo(m, rv), big.NewRat(1, int64(n)))).Cmp(big.NewRat(1, 100000000)) > 0 {
			return bad()
		}
	}
	r.Weights, r.ExactWeights = c038Weights(w)
	r.RiskParityWeights, _ = c038Weights(rw)
	e := c038Cov(ev, n)
	if r.TrainVariance, ok = c038Display(c038Var(a, w), false); !ok {
		return bad()
	}
	if r.TrainRiskParityVariance, ok = c038Display(rv, false); !ok {
		return bad()
	}
	if r.EvalVolatility, ok = c038Display(c038Var(e, w), true); !ok {
		return bad()
	}
	if r.EvalRiskParityVolatility, ok = c038Display(c038Var(e, rw), true); !ok {
		return bad()
	}
	r.Defined = true
	r.Status = "COMPLETE_SYNTHETIC_VARIANCE_DIAGNOSTIC"
	return r, nil
}
