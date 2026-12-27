package strategy

import (
	"errors"
	"math"
	"sort"
)

// KILEV04Score represents a factor score and its associated target outcome.
type KILEV04Score struct {
	AssetID string
	Factor  float64
	Target  float64
}

// KILEV04Result summarizes the binned evaluation.
// CountPerBin contains the number of assets in each bin.
// MeanTargetPerBin contains the mean target in each bin.
// Monotonic reports whether adjacent mean targets are monotonically
// non‑decreasing according to the bin ordering.
// TopMinusBottom is the difference between the mean target of the highest
// bin and the lowest bin.
type KILEV04Result struct {
	CountPerBin      []int
	MeanTargetPerBin []float64
	Monotonic        bool
	TopMinusBottom   float64
}

// KILEV04QuantileMonotonicity bins the provided scores according to the
// supplied cutpoints. If cutpoints is nil or empty, an automatic
// quantile‑style binning with up to five bins is performed.
// The function validates inputs, returns a KILEV04Result describing the binned
// distribution and whether the mean targets are monotonically increasing.
func KILEV04QuantileMonotonicity(scores []KILEV04Score, cutpoints []float64) (KILEV04Result, error) {
	if len(scores) == 0 {
		return KILEV04Result{}, errors.New("no scores provided")
	}
	// Helper to detect finiteness.
	isFinite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	for _, s := range scores {
		if !isFinite(s.Factor) || !isFinite(s.Target) {
			return KILEV04Result{}, errors.New("non‑finite factor or target")
		}
	}

	// Resolve bin boundaries.
	bounds := []float64{}
	if len(cutpoints) == 0 {
		// Automatic default: up to five bins over distinct factor values.
		distinct := make(map[float64]struct{})
		for _, s := range scores {
			distinct[s.Factor] = struct{}{}
		}
		vals := make([]float64, 0, len(distinct))
		for v := range distinct {
			vals = append(vals, v)
		}
		sort.Float64s(vals)
		if len(vals) <= 1 {
			// Nothing to cut.
			bounds = []float64{}
		} else {
			nBins := int(math.Min(5, float64(len(vals)-1)))
			step := float64(len(vals)-1) / float64(nBins)
			for i := 1; i < nBins; i++ {
				idx := int(math.Round(float64(i) * step))
				if idx < len(vals) {
					bounds = append(bounds, vals[idx])
				}
			}
		}
	} else {
		copyBound := make([]float64, len(cutpoints))
		copy(copyBound, cutpoints)
		sort.Float64s(copyBound)
		bounds = copyBound
	}

	// Bin data structure.
	type bin struct {
		count int
		sum   float64
	}
	bins := make([]bin, len(bounds)+1)

	// Allocate into bins.
	for _, s := range scores {
		idx := 0
		for idx < len(bounds) && s.Factor >= bounds[idx] {
			idx++
		}
		bins[idx].count++
		bins[idx].sum += s.Target
	}

	// Prepare result.
	r := KILEV04Result{
		CountPerBin:      make([]int, len(bins)),
		MeanTargetPerBin: make([]float64, len(bins)),
	}
	for i, b := range bins {
		r.CountPerBin[i] = b.count
		if b.count > 0 {
			r.MeanTargetPerBin[i] = b.sum / float64(b.count)
		} else {
			r.MeanTargetPerBin[i] = math.NaN()
		}
	}

	// Monotonicity check: require all bins non‑empty.
	mono := true
	for i := 1; i < len(r.MeanTargetPerBin); i++ {
		if math.IsNaN(r.MeanTargetPerBin[i-1]) || math.IsNaN(r.MeanTargetPerBin[i]) {
			mono = false
			break
		}
		if r.MeanTargetPerBin[i] < r.MeanTargetPerBin[i-1]-1e-12 {
			mono = false
			break
		}
	}
	r.Monotonic = mono

	if len(r.MeanTargetPerBin) >= 2 {
		top := r.MeanTargetPerBin[len(r.MeanTargetPerBin)-1]
		bottom := r.MeanTargetPerBin[0]
		if !math.IsNaN(top) && !math.IsNaN(bottom) {
			r.TopMinusBottom = top - bottom
		} else {
			r.TopMinusBottom = math.NaN()
		}
	} else {
		r.TopMinusBottom = math.NaN()
	}

	return r, nil
}
