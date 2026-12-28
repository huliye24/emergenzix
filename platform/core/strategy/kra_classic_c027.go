package strategy

import (
	"errors"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type T900x341C027Result struct {
	VWAP      float64
	LastClose float64
	Deviation float64
	Signal    string
	Status    string
	N         int
}

// C027VWAPDeviation computes the cumulative volume-weighted typical price and
// a mean-reversion diagnostic signal. It is independent of execution VWAP.
func T900x341C027VWAPDeviation(bars []domain.Bar, threshold float64) (T900x341C027Result, error) {
	out := T900x341C027Result{Status: "UNKNOWN"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if len(bars) == 0 || len(bars) > 100000 || threshold < 0 || !finite(threshold) {
		return out, errors.New("invalid VWAP inputs")
	}
	totalVol, pv := 0.0, 0.0
	for _, b := range bars {
		if !finite(b.High) || !finite(b.Low) || !finite(b.Close) || !finite(b.Volume) || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.Volume < 0 || b.High < b.Low {
			return out, errors.New("invalid bar")
		}
		if b.Volume > 0 {
			typ := (b.High + b.Low + b.Close) / 3
			pv += typ * b.Volume
			totalVol += b.Volume
		}
	}
	out.N = len(bars)
	if totalVol == 0 || !finite(pv) || !finite(totalVol) {
		return out, nil
	}
	out.VWAP = pv / totalVol
	out.LastClose = bars[len(bars)-1].Close
	out.Deviation = (out.LastClose - out.VWAP) / out.VWAP
	if !finite(out.Deviation) {
		return T900x341C027Result{Status: "UNKNOWN"}, errors.New("deviation overflow")
	}
	switch {
	case out.Deviation > threshold:
		out.Signal = "short"
	case out.Deviation < -threshold:
		out.Signal = "long"
	default:
		out.Signal = "flat"
	}
	out.Status = "OK"
	return out, nil
}
