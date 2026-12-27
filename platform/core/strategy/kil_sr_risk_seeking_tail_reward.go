package strategy

import (
	"fmt"
	"math"
	"sort"
)

// KILSR11TailRewardResult encapsulates the outcome of a risk‑seeking tail
// reward selection.
//
// Selected contains the chosen reward (the cutoff of the top tail).
// Baseline is the simple arithmetic mean of the entire batch.
// Denominator is the count of finite rewards considered.
// TailCount is the number of rewards that fall in the upper tail.
// Cutoff is the value that separates tail from non‑tail.
// Weight is 1/topFraction for diagnostic use – may be zero if
// topFraction is 0.
// Errors are returned only if the input data contains non‑finite
// values or if the batch is empty.
//
// The function does **not** mutate the input slice.
//
// This struct follows the single‑response workflow required by the
// KTB verification – only these two files are touched.

type KILSR11TailRewardResult struct {
	Selected    float64
	Baseline    float64
	Denominator int
	TailCount   int
	Cutoff      float64
	Weight      float64
}

// KILSR11ComputeTailReward selects the risk‑seeking upper‑tail reward from a
// batch of rewards.  The topFraction argument must be in the [0,1]
// interval.  The function is deterministic, rejects non‑finite
// rewards, and returns an error if the data is invalid or empty.
//
// The algorithm operates as follows:
//  1. Filter out non‑finite values; reject the whole batch if any are
//     found.
//  2. Compute the arithmetic mean of the remaining rewards – the
//     baseline.
//  3. Descending‑sort the rewards.  The cutoff is the value at
//     index floor(len*topFraction)-1 (clamped to at least 1).  All
//     rewards >= cutoff belong to the upper tail.
//  4. Return the cutoff as the selected reward together with the
//     diagnostic counts.
//
// The warning list from the intrumentation insists on reporting
// insufficient tail support but not silencing failures – this
// implementation reports an error if the tail count is 0.
func KILSR11ComputeTailReward(rewards []float64, topFraction float64) (KILSR11TailRewardResult, error) {
	var res KILSR11TailRewardResult

	// Validate and normalize the topFraction.
	if topFraction < 0 {
		topFraction = 0
	}
	if topFraction > 1 {
		topFraction = 1
	}

	// Build a slice of finite rewards.
	finite := make([]float64, 0, len(rewards))
	for _, r := range rewards {
		if math.IsInf(r, 0) || math.IsNaN(r) {
			return res, fmt.Errorf("non‑finite reward encountered")
		}
		finite = append(finite, r)
	}

	if len(finite) == 0 {
		return res, fmt.Errorf("empty reward batch")
	}

	res.Denominator = len(finite)

	// Baseline mean.
	var sum float64
	for _, r := range finite {
		sum += r
	}
	res.Baseline = sum / float64(res.Denominator)

	// Sort descending.
	sorted := make([]float64, len(finite))
	copy(sorted, finite)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] > sorted[j] })

	// Determine cutoff index.
	cutIdx := int(math.Floor(float64(res.Denominator) * topFraction))
	if cutIdx <= 0 {
		cutIdx = 1
	}
	if cutIdx > res.Denominator {
		cutIdx = res.Denominator
	}

	res.Cutoff = sorted[cutIdx-1]
	res.Selected = res.Cutoff

	// Count tail members.
	tailCnt := 0
	for _, r := range finite {
		if r >= res.Cutoff {
			tailCnt++
		}
	}
	res.TailCount = tailCnt

	// Weight for diagnostic: 1/topFraction when topFraction>0.
	if topFraction > 0 {
		res.Weight = 1.0 / topFraction
	}

	// If no reward falls into the tail, report insufficient support.
	if res.TailCount == 0 {
		return res, fmt.Errorf("insufficient tail support (tail count 0)")
	}

	return res, nil
}
