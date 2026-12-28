package historical

import (
	"errors"
	"math"
)

type T900x169CUSUMResult struct {
	Crossing  bool
	Index     int
	Direction int
	CPlus     float64
	CMinus    float64
	Scores    []float64
}

// CUSUMDetect is a two-sided fixed-reference tabular CUSUM diagnostic. It
// stops at the first threshold crossing and never consults later observations.
func T900x169CUSUMDetect(observations []float64, mu, allowance, threshold float64) (T900x169CUSUMResult, error) {
	out := T900x169CUSUMResult{Index: -1}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if len(observations) == 0 || len(observations) > 1000000 || !finite(mu) || !finite(allowance) || !finite(threshold) ||
		allowance < 0 || threshold <= 0 {
		return out, errors.New("invalid CUSUM parameters")
	}
	cplus, cminus := 0.0, 0.0
	for i, x := range observations {
		if !finite(x) {
			return out, errors.New("non-finite observation")
		}
		cplus = math.Max(0, cplus+x-mu-allowance)
		cminus = math.Max(0, cminus+mu-x-allowance)
		if !finite(cplus) || !finite(cminus) {
			return out, errors.New("CUSUM arithmetic overflow")
		}
		out.CPlus, out.CMinus = cplus, cminus
		out.Scores = append(out.Scores, cplus, cminus)
		if cplus >= threshold || cminus >= threshold {
			out.Crossing = true
			out.Index = i
			if cplus >= threshold && (cminus < threshold || cplus >= cminus) {
				out.Direction = 1
			} else {
				out.Direction = -1
			}
			return out, nil
		}
	}
	return out, nil
}
