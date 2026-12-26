package historical

import (
	"errors"
	"math"
	"strings"
)

// ME32 compares observed agreement. It never removes a strategy.
type ME32Signal struct {
	Source string
	Side   int
	Known  bool
}
type ME32Pair struct {
	Window, Available int64
	A, B              ME32Signal
}
type ME32Report struct {
	Expected, Paired, SameSource, SameSignal, Conflict, Unknown, Flat int
	Agreement                                                         float64
	Candidate                                                         bool
}

func ME32Compare(asset, state, familyVersionA, familyVersionB string, rows []ME32Pair, cutoff int64, minOverlap int, threshold float64) (ME32Report, error) {
	var r, z ME32Report
	for _, s := range []string{asset, state, familyVersionA, familyVersionB} {
		if strings.TrimSpace(s) == "" {
			return z, errors.New("missing identity")
		}
	}
	if familyVersionA == familyVersionB || cutoff <= 0 || len(rows) > 100000 || minOverlap < 1 || math.IsNaN(threshold) || threshold <= 0 || threshold > 1 {
		return z, errors.New("invalid plan")
	}
	r.Expected = len(rows)
	for i, x := range rows {
		if x.Window <= 0 || x.Available < x.Window || x.Available > cutoff || i > 0 && x.Window <= rows[i-1].Window {
			return z, errors.New("time")
		}
		for _, s := range []ME32Signal{x.A, x.B} {
			if s.Known && (s.Side < -1 || s.Side > 1 || strings.TrimSpace(s.Source) == "") {
				return z, errors.New("signal")
			}
		}
		if !x.A.Known || !x.B.Known {
			r.Unknown++
			continue
		}
		if x.A.Side == 0 || x.B.Side == 0 {
			r.Flat++
			continue
		}
		r.Paired++
		if x.A.Source == x.B.Source {
			r.SameSource++
		}
		if x.A.Side == x.B.Side {
			r.SameSignal++
		} else {
			r.Conflict++
		}
	}
	if r.Paired > 0 {
		r.Agreement = float64(r.SameSignal) / float64(r.Paired)
		r.Candidate = r.Paired >= minOverlap && r.Agreement >= threshold
	}
	return r, nil
}
