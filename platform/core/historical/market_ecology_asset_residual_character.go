package historical

import (
	"math"
	"strings"
)

// Returns are fractional, times are positive UTC ticks. Scales are population RMS.
// BTC is its own unhedged reference. No validation returns enter the frozen beta.
type ResidualPlan struct {
	Asset, Version                string
	TrainEnd, Start, Step, Cutoff int64
	Beta, Extreme                 float64
}
type ResidualPair struct {
	Asset, Version         string
	At, BTCAt, Available   int64
	AssetReturn, BTCReturn float64
}
type ResidualStats struct {
	Expected, Valid, Positive, Negative, Extreme int
	Mean, Min, Max, RawRMS, ResidualRMS          float64
	Defined                                      bool
}

func AssetResiduals(p ResidualPlan, v []ResidualPair) (ResidualStats, bool) {
	bad := ResidualStats{}
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	if strings.TrimSpace(p.Asset) == "" || p.Version == "" || p.TrainEnd <= 0 || p.TrainEnd >= p.Start || p.Step <= 0 || p.Cutoff < p.Start || (p.Cutoff-p.Start)/p.Step >= 100000 || p.Extreme <= 0 || !finite(p.Beta) || !finite(p.Extreme) || p.Asset == "BTC" && p.Beta != 0 {
		return bad, false
	}
	r := ResidualStats{Expected: int((p.Cutoff-p.Start)/p.Step) + 1}
	if len(v) > r.Expected {
		return bad, false
	}
	var prev int64
	for _, x := range v {
		if x.Asset != p.Asset || x.Version != p.Version || x.At != x.BTCAt || x.At <= prev || x.At < p.Start || x.At > p.Cutoff || (x.At-p.Start)%p.Step != 0 || x.Available < x.At || x.Available > p.Cutoff || x.Available-x.At >= p.Step {
			return bad, false
		}
		prev = x.At
		z := x.AssetReturn - p.Beta*x.BTCReturn
		if !finite(z) {
			return bad, false
		}
		if r.Valid == 0 || z < r.Min {
			r.Min = z
		}
		if r.Valid == 0 || z > r.Max {
			r.Max = z
		}
		if z > 0 {
			r.Positive++
		} else if z < 0 {
			r.Negative++
		}
		if math.Abs(z) >= p.Extreme {
			r.Extreme++
		}
		r.Valid++
		r.Mean += z
		r.RawRMS += x.AssetReturn * x.AssetReturn
		r.ResidualRMS += z * z
	}
	if !finite(r.Mean) || !finite(r.RawRMS) || !finite(r.ResidualRMS) {
		return bad, false
	}
	if r.Valid > 0 {
		n := float64(r.Valid)
		r.Mean /= n
		r.RawRMS = math.Sqrt(r.RawRMS / n)
		r.ResidualRMS = math.Sqrt(r.ResidualRMS / n)
	}
	r.Defined = r.Valid == r.Expected && r.Valid >= 2
	return r, true
}
