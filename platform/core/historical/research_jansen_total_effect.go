package historical

import (
	"errors"
	"math"
	"slices"
)

type FactorData struct{ A, B, ABi []float64 }
type JansenArm struct {
	Design string
	IDs    []string
	Values []float64
}
type JansenResult struct {
	Defined  bool
	Variance float64
	Effects  map[string]float64
}

// JansenEffects assumes caller-qualified independent inputs. Each hybrid
// replaces exactly the named column of A by B. Finite estimates are not clipped.
func JansenEffects(a, b JansenArm, hybrids map[string]JansenArm, qualified bool) (JansenResult, error) {
	bad := errors.New("unqualified or misaligned Jansen design")
	n := len(a.IDs)
	if !qualified || n < 2 || len(hybrids) == 0 || n > 1000000/len(hybrids) || a.Design == "" {
		return JansenResult{}, bad
	}
	seen := map[string]bool{}
	for _, id := range a.IDs {
		if id == "" || seen[id] {
			return JansenResult{}, bad
		}
		seen[id] = true
	}
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	valid := func(x JansenArm) bool {
		if x.Design != a.Design || !slices.Equal(x.IDs, a.IDs) || len(x.Values) != n {
			return false
		}
		for _, v := range x.Values {
			if !finite(v) {
				return false
			}
		}
		return true
	}
	if !valid(a) || !valid(b) {
		return JansenResult{}, bad
	}
	for id, x := range hybrids {
		if id == "" || !valid(x) {
			return JansenResult{}, bad
		}
	}
	avg, m2 := 0., 0.
	count := 0
	for _, arm := range []JansenArm{a, b} {
		for _, v := range arm.Values {
			count++
			delta := v - avg
			avg += delta / float64(count)
			m2 += delta * (v - avg)
		}
	}
	v := m2 / float64(2*n)
	if !finite(2*v) || v < 0 {
		return JansenResult{}, bad
	}
	if v == 0 {
		return JansenResult{}, nil
	}
	r := JansenResult{true, v, map[string]float64{}}
	for name, arm := range hybrids {
		ss := 0.
		for i, x := range arm.Values {
			d := a.Values[i] - x
			ss += d * d
		}
		est := (ss / float64(n)) / (2 * v)
		if !finite(est) {
			return JansenResult{}, bad
		}
		r.Effects[name] = est
	}
	return r, nil
}
