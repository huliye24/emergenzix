package strategy

import (
	"math"
	"sort"
)

// KILEV05HorizonIC holds IC metrics for a single horizon.
// Unknown is true if the support is zero or the correlation cannot be computed.
// Support indicates the number of matched prediction/label pairs used.
// IC is Pearson correlation coefficient, RankIC is Spearman rank correlation.
// Both are in the range [-1, 1].
// For Unknown horizons IC and RankIC are NaN.
// The struct fields are exported for test visibility.
type KILEV05HorizonIC struct {
	Horizon int
	Support int
	IC      float64
	RankIC  float64
	Unknown bool
}

// KILEV05ComputeICDecay takes two maps keyed by horizon index. For each horizon
// it computes the number of matched pairs (minimum length of vectors), the
// Pearson (IC) and Spearman (RankIC) correlations. If either prediction
// or label slice is missing, the horizon is marked Unknown with zero support.
// If the support is zero or the standard deviation of either vector is
// zero, correlations are set to NaN and Unknown is true.
// The returned slice is sorted by the Horizon key.
func KILEV05ComputeICDecay(predictions map[int][]float64, labels map[int][]float64) []KILEV05HorizonIC {
	var res []KILEV05HorizonIC
	handled := make(map[int]bool)
	// collect all horizons
	for h := range predictions {
		handled[h] = true
	}
	for h := range labels {
		handled[h] = true
	}
	for h := range handled {
		pred, okPred := predictions[h]
		lab, okLab := labels[h]
		if !okPred || !okLab || len(pred) == 0 || len(lab) == 0 {
			res = append(res, KILEV05HorizonIC{Horizon: h, Support: 0, IC: math.NaN(), RankIC: math.NaN(), Unknown: true})
			continue
		}
		minLen := len(pred)
		if len(lab) < minLen {
			minLen = len(lab)
		}
		support := minLen
		if support == 0 {
			res = append(res, KILEV05HorizonIC{Horizon: h, Support: 0, IC: math.NaN(), RankIC: math.NaN(), Unknown: true})
			continue
		}
		preds := pred[:support]
		labs := lab[:support]
		ic := kilev05Pearson(preds, labs)
		rankIC := kilev05Spearman(preds, labs)
		unknown := false
		if math.IsNaN(ic) || math.IsNaN(rankIC) {
			unknown = true
		}
		res = append(res, KILEV05HorizonIC{Horizon: h, Support: support, IC: ic, RankIC: rankIC, Unknown: unknown})
	}
	// sort by Horizon ascending
	sort.Slice(res, func(i, j int) bool { return res[i].Horizon < res[j].Horizon })
	return res
}

// kilev05Pearson returns Pearson correlation coefficient for two equal‑length slices.
// If either standard deviation is zero, returns NaN.
func kilev05Pearson(x, y []float64) float64 {
	if len(x) != len(y) || len(x) == 0 {
		return math.NaN()
	}
	var sumX, sumY float64
	for i := range x {
		sumX += x[i]
		sumY += y[i]
	}
	meanX := sumX / float64(len(x))
	meanY := sumY / float64(len(y))
	var cov, varX, varY float64
	for i := range x {
		dx := x[i] - meanX
		dy := y[i] - meanY
		cov += dx * dy
		varX += dx * dx
		varY += dy * dy
	}
	if varX == 0 || varY == 0 {
		return math.NaN()
	}
	return cov / math.Sqrt(varX*varY)
}

// kilev05Spearman computes Spearman rank correlation. It kilev05Ranks the values and then uses Pearson.
func kilev05Spearman(x, y []float64) float64 {
	if len(x) != len(y) || len(x) == 0 {
		return math.NaN()
	}
	rx := kilev05Ranks(x)
	ry := kilev05Ranks(y)
	return kilev05Pearson(rx, ry)
}

// kilev05Ranks returns the rank (average for ties) of each element in the slice.
func kilev05Ranks(vals []float64) []float64 {
	n := len(vals)
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}
	// sort indices by corresponding value
	sort.Slice(indices, func(i, j int) bool { return vals[indices[i]] < vals[indices[j]] })
	rankVals := make([]float64, n)
	for r := 0; r < n; {
		start := r
		for r+1 < n && vals[indices[r]] == vals[indices[r+1]] {
			r++
		}
		end := r
		// average rank for ties
		avg := float64(start+end+2) / 2.0
		for i := start; i <= end; i++ {
			rankVals[indices[i]] = avg
		}
		r++
	}
	return rankVals
}
