package historical

import (
	"errors"
	"math"
)

type CUSUMSample struct {
	At    int64
	Value float64
}
type CUSUMCrossing struct {
	Step, Direction int
	Plus, Minus     float64
}

// Step is one-based. Direction zero denotes no crossing. Positive wins ties.
func FirstCUSUM(x []CUSUMSample, mu, k, h float64) (CUSUMCrossing, error) {
	bad := errors.New("invalid CUSUM input")
	var r, z CUSUMCrossing
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if len(x) == 0 || len(x) > 100000 || !finite(mu) || !finite(k) || !finite(h) || k < 0 || h <= 0 {
		return z, bad
	}
	for i, a := range x {
		if !finite(a.Value) || a.At < 0 || i > 0 && a.At <= x[i-1].At || i > 1 && a.At-x[i-1].At != x[1].At-x[0].At {
			return z, bad
		}
		delta := a.Value - mu
		p, m := r.Plus+delta-k, r.Minus-delta-k
		if !finite(p) || !finite(m) {
			return z, bad
		}
		r.Plus, r.Minus = math.Max(0, p), math.Max(0, m)
		if r.Plus >= h || r.Minus >= h {
			r.Step = i + 1
			r.Direction = 1
			if r.Plus < h {
				r.Direction = -1
			}
			return r, nil
		}
	}
	return r, nil
}
