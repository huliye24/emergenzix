package historical

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

// MaxResearchSensitivityBlocks bounds the offline computation and output.
const MaxResearchSensitivityBlocks = 100000

// ResearchBlockMean is one frozen, caller-provided paired candidate-minus-
// baseline mean. Every block has exactly equal weight, independent of its size.
type ResearchBlockMean struct {
	BlockID        string
	MeanDifference float64
}

// ResearchBlockExclusion describes the mean after omitting exactly one block.
// FloorRelation is -1, 0 or +1 (below, equal to or above the preregistered floor).
// It is evaluated before float64 rounding, as is SignChanged.
type ResearchBlockExclusion struct {
	BlockID         string
	RemainingBlocks int
	Mean            float64
	AbsoluteChange  float64
	FloorRelation   int
	SignChanged     bool
}

// ResearchBlockSensitivity is descriptive evidence only, not a confidence
// interval, hypothesis test, proof of independence or trading approval.
type ResearchBlockSensitivity struct {
	Blocks               int
	RemainingPerOmission int
	Floor                float64
	OverallMean          float64
	OverallFloorRelation int
	MinLeaveOneOutMean   float64
	MaxLeaveOneOutMean   float64
	MaxAbsoluteChange    float64
	AnySignChanged       bool
	Exclusions           []ResearchBlockExclusion
}

func blockSensitivityFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

func blockSensitivityAsFloat(r *big.Rat) (float64, error) {
	x, _ := r.Float64()
	if !blockSensitivityFinite(x) {
		return 0, fmt.Errorf("block sensitivity result out of float64 range")
	}
	return x, nil
}

// LeaveOneBlockOutSensitivity calculates every leave-one-out equal-block mean.
// The input block IDs are frozen and case-sensitive; surrounding whitespace
// is rejected rather than silently merging identifiers. Output is sorted by ID.
//
// For n blocks with sum S, the full mean is S/n and excluding block i gives
// (S-x_i)/(n-1). Exact rational arithmetic over the finite binary64 inputs
// avoids cancellation and intermediate floating overflow near the floor.
// Only final reported means/changes are rounded to float64. A change to or
// from exact equality with the floor counts as a sign change. Sorting costs
// O(n log n), and the aggregate and exclusion passes use O(n) arithmetic
// operations (bounded input size, fixed binary64 input precision).
func LeaveOneBlockOutSensitivity(blocks []ResearchBlockMean, floor float64) (ResearchBlockSensitivity, error) {
	var zero ResearchBlockSensitivity
	n := len(blocks)
	if n < 2 || n > MaxResearchSensitivityBlocks {
		return zero, fmt.Errorf("block count must be between 2 and %d", MaxResearchSensitivityBlocks)
	}
	if !blockSensitivityFinite(floor) {
		return zero, fmt.Errorf("non-finite descriptive floor")
	}
	ordered := append([]ResearchBlockMean(nil), blocks...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].BlockID < ordered[j].BlockID })

	var total, value big.Rat
	for i, b := range ordered {
		if b.BlockID == "" || strings.TrimSpace(b.BlockID) != b.BlockID {
			return zero, fmt.Errorf("invalid block identifier at sorted index %d", i)
		}
		if i > 0 && ordered[i-1].BlockID == b.BlockID {
			return zero, fmt.Errorf("duplicate block identifier at sorted index %d", i)
		}
		if !blockSensitivityFinite(b.MeanDifference) {
			return zero, fmt.Errorf("non-finite mean at sorted index %d", i)
		}
		value.SetFloat64(b.MeanDifference)
		total.Add(&total, &value)
	}
	var size, remaining, floorRat, mean big.Rat
	size.SetInt64(int64(n))
	remaining.SetInt64(int64(n - 1))
	floorRat.SetFloat64(floor)
	mean.Quo(&total, &size)
	overall, err := blockSensitivityAsFloat(&mean)
	if err != nil {
		return zero, err
	}
	result := ResearchBlockSensitivity{
		Blocks: n, RemainingPerOmission: n - 1, Floor: floor,
		OverallMean: overall, OverallFloorRelation: mean.Cmp(&floorRat),
		Exclusions: make([]ResearchBlockExclusion, 0, n),
	}
	var loo, change, min, max, maxChange big.Rat
	for i, b := range ordered {
		value.SetFloat64(b.MeanDifference)
		loo.Sub(&total, &value).Quo(&loo, &remaining)
		change.Sub(&loo, &mean).Abs(&change)
		rounded, err := blockSensitivityAsFloat(&loo)
		if err != nil {
			return zero, err
		}
		absolute, err := blockSensitivityAsFloat(&change)
		if err != nil {
			return zero, err
		}
		relation := loo.Cmp(&floorRat)
		entry := ResearchBlockExclusion{
			BlockID: b.BlockID, RemainingBlocks: n - 1, Mean: rounded,
			AbsoluteChange: absolute, FloorRelation: relation,
			SignChanged: relation != result.OverallFloorRelation,
		}
		result.Exclusions = append(result.Exclusions, entry)
		result.AnySignChanged = result.AnySignChanged || entry.SignChanged
		if i == 0 || loo.Cmp(&min) < 0 {
			min.Set(&loo)
			result.MinLeaveOneOutMean = rounded
		}
		if i == 0 || loo.Cmp(&max) > 0 {
			max.Set(&loo)
			result.MaxLeaveOneOutMean = rounded
		}
		if i == 0 || change.Cmp(&maxChange) > 0 {
			maxChange.Set(&change)
			result.MaxAbsoluteChange = absolute
		}
	}
	return result, nil
}
