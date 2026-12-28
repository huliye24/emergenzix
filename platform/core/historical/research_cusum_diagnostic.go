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
	// Scores contains successive (CPlus,CMinus) pairs for the consumed prefix.
	Scores []float64
}

// T900x169CUSUMSample represents a quote-free synthetic observation at a
// nonnegative UTC epoch tick. All At values must use the same time unit.
type T900x169CUSUMSample struct {
	At    int64
	Value float64
}

// T900x169CUSUMDetect is a two-sided fixed-reference tabular CUSUM diagnostic.
// The caller supplies one finite observation per consecutive equally spaced
// slot; this ordinal API has no time metadata. It stops at the first threshold
// crossing and never consults later observations. For explicit time validation
// use T900x169CUSUMDetectTimed. If both sides cross, the larger score wins,
// with positive taking an exact tie.
func T900x169CUSUMDetect(observations []float64, mu, allowance, threshold float64) (T900x169CUSUMResult, error) {
	return t900x169CUSUM(len(observations), func(i int) (float64, error) {
		return observations[i], nil
	}, mu, allowance, threshold)
}

// T900x169CUSUMDetectTimed additionally rejects non-increasing times and
// nonuniform gaps in the consumed prefix. The first two consumed timestamps
// establish its spacing; no missing slots are interpolated. Future rows are not
// validated after crossing. As with the ordinal API, Index is zero-based.
func T900x169CUSUMDetectTimed(observations []T900x169CUSUMSample, mu, allowance, threshold float64) (T900x169CUSUMResult, error) {
	return t900x169CUSUM(len(observations), func(i int) (float64, error) {
		s := observations[i]
		if s.At < 0 || (i > 0 && s.At <= observations[i-1].At) ||
			(i > 1 && s.At-observations[i-1].At != observations[1].At-observations[0].At) {
			return 0, errors.New("invalid or nonuniform CUSUM timestamp")
		}
		return s.Value, nil
	}, mu, allowance, threshold)
}

func t900x169CUSUM(n int, sample func(int) (float64, error), mu, allowance, threshold float64) (T900x169CUSUMResult, error) {
	out := T900x169CUSUMResult{Index: -1}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if n == 0 || n > 1000000 || !finite(mu) || !finite(allowance) || !finite(threshold) ||
		allowance < 0 || threshold <= 0 {
		return out, errors.New("invalid CUSUM parameters")
	}
	cplus, cminus := 0.0, 0.0
	for i := 0; i < n; i++ {
		x, err := sample(i)
		if err != nil {
			return out, err
		}
		if !finite(x) {
			return out, errors.New("non-finite observation")
		}
		// Center and subtract the allowance before adding to the score.
		// Adding either large, offsetting term first can lose the prior score.
		delta := x - mu
		if !finite(delta) {
			return out, errors.New("CUSUM arithmetic overflow")
		}
		up, down := delta-allowance, -delta-allowance
		if !finite(up) || !finite(down) {
			return out, errors.New("CUSUM arithmetic overflow")
		}
		p, m := cplus+up, cminus+down
		// Reject nonfinite intermediates before truncating negative scores;
		// clipping -Inf to zero would otherwise hide arithmetic overflow.
		if !finite(p) || !finite(m) {
			return out, errors.New("CUSUM arithmetic overflow")
		}
		cplus, cminus = math.Max(0, p), math.Max(0, m)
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
