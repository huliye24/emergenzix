package historical

import (
	"errors"
	"fmt"
)

// TradeMetric represents a single historical trade event used for concentration analysis.
// Size is the trade size in units. Volume is the monetary value of the trade and must be positive.
// Both fields must be positive; otherwise the analysis fails.
type ME23TradeMetric struct {
	Size   int64
	Volume float64
}

// ConcentrationResult holds the concentration analysis outcomes.
// Frequencies maps bucket indices to the number of trades that fit that bucket.
// Shares maps bucket indices to the fraction of total trade volume allocated to that bucket.
// Unclassified counts trades that could not be assigned to any bucket.
// HeadConcentrationRatio indicates the highest volume share among buckets.
// 0 <= HeadConcentrationRatio <= 1.
type ME23ConcentrationResult struct {
	Frequencies            map[int]int
	Shares                 map[int]float64
	Unclassified           int
	HeadConcentrationRatio float64
}

// AnalyzeTradeSizeConcentration evaluates how trade sizes distribute across specified buckets.
// Parameters:
//
//	trades: slice of TradeMetric.
//	thresholds: sorted, positive, strictly increasing bucket upper bounds.
//
// Returns a ConcentrationResult and an error for invalid input.
func ME23AnalyzeTradeSizeConcentration(trades []ME23TradeMetric, thresholds []int64) (ME23ConcentrationResult, error) {
	var res ME23ConcentrationResult
	res.Frequencies = make(map[int]int)
	res.Shares = make(map[int]float64)
	totalVolume := 0.0

	if len(thresholds) == 0 {
		return res, errors.New("thresholds slice cannot be empty")
	}
	// Validate thresholds: ascending, positive, unique
	for i, v := range thresholds {
		if v <= 0 {
			return res, fmt.Errorf("threshold %d <= 0", v)
		}
		if i > 0 && v <= thresholds[i-1] {
			return res, fmt.Errorf("thresholds not strictly increasing: %d <= %d", v, thresholds[i-1])
		}
	}

	// Assign trades to buckets and aggregate volumes
	bucketVolumes := make(map[int]float64)
	for _, tr := range trades {
		if tr.Size <= 0 {
			return res, fmt.Errorf("trade size %d is not positive", tr.Size)
		}
		if tr.Volume <= 0 {
			return res, fmt.Errorf("trade volume %f is not positive", tr.Volume)
		}
		totalVolume += tr.Volume
		placed := false
		for idx, th := range thresholds {
			if tr.Size <= th {
				res.Frequencies[idx]++
				bucketVolumes[idx] += tr.Volume
				placed = true
				break
			}
		}
		if !placed {
			res.Unclassified++
		}
	}

	// Compute volume shares per bucket
	for idx, vol := range bucketVolumes {
		res.Shares[idx] = vol / totalVolume
	}

	// Determine head concentration ratio (max bucket share)
	maxShare := 0.0
	for _, s := range res.Shares {
		if s > maxShare {
			maxShare = s
		}
	}
	res.HeadConcentrationRatio = maxShare

	return res, nil
}

// End of trade size concentration analysis implementation.
