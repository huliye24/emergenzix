package historical

import (
	"errors"
	"math"
)

// DrawdownEpisode contains details of a single drawdown episode.
// The episode always starts at the peak that existed before the episode began.
// If the episode is fully recovered, RecoveryIndex/Time/Value are set to the
// last point before the recovery (i.e. the point at or before the peak again).
// If the episode is not recovered, the Recovery fields are nil.
// Runtimes are expressed in the same units as the input timestamps.
// The episode's underwater duration is RecoveryTime - TroughTime if
// recovered, otherwise LastTimestamp - TroughTime.
// The Depth is the fractional drop from peak to trough.
// The Episode fields are intentionally simple for ease of use in tests.
//
// Note: indices refer to the position within the original slices.
//
// Time and value values are left unchanged.

type DrawdownEpisode struct {
	PeakIndex          int
	PeakTime           int64
	PeakValue          float64
	TroughIndex        int
	TroughTime         int64
	TroughValue        float64
	RecoveryIndex      *int
	RecoveryTime       *int64
	RecoveryValue      *float64
	Depth              float64
	UnderwaterDuration int64
}

// DrawdownResult is the output of AnalyzeDrawdownEpisodes.
// MaxDepth is the maximum depth among all episodes.
// Episodes contains episodes in chronological order.
// If no episodes are found, Episodes is nil.

type DrawdownResult struct {
	MaxDepth float64
	Episodes []DrawdownEpisode
}

// AnalyzeDrawdownEpisodes scans a chronological series of timestamps and
// positive equity values and identifies contiguous drawdown episodes.
// It returns the maximum drawdown observed as MaxDepth, and a slice of
// DrawdownEpisode with details of each episode.
//
// Validation:
//   - times and values must be non‑nil and of equal length.
//   - timestamps must be strictly increasing.
//   - values must be finite and >0.
//   - if any validation fails, an error is returned.
//
// The function does not modify the input slices.
func AnalyzeDrawdownEpisodes(times []int64, values []float64) (DrawdownResult, error) {
	if len(times) != len(values) {
		return DrawdownResult{}, errors.New("times and values length mismatch")
	}
	n := len(times)
	if n == 0 {
		return DrawdownResult{MaxDepth: 0, Episodes: nil}, nil
	}

	// Validation checks.
	for i := 0; i < n; i++ {
		if !r163Finite(values[i]) {
			return DrawdownResult{}, errors.New("non‑finite value encountered")
		}
		if values[i] <= 0 {
			return DrawdownResult{}, errors.New("non‑positive value encountered")
		}
		if i > 0 {
			if times[i] <= times[i-1] {
				return DrawdownResult{}, errors.New("timestamps must be strictly increasing")
			}
			if !r163Finite(float64(times[i])) {
				return DrawdownResult{}, errors.New("non‑finite timestamp")
			}
		}
	}

	// Edge case with one point.
	if n == 1 {
		return DrawdownResult{MaxDepth: 0, Episodes: nil}, nil
	}

	peakIdx := 0
	peakVal := values[0]
	peakTime := times[0]
	maxDepth := 0.0
	var episodes []DrawdownEpisode
	var curr *DrawdownEpisode

	for i := 1; i < n; i++ {
		v := values[i]
		t := times[i]
		if v >= peakVal { // new peak or equal
			if curr != nil {
				recIdx := i
				recTime := times[recIdx]
				recVal := values[recIdx]
				curr.RecoveryIndex = &recIdx
				curr.RecoveryTime = &recTime
				curr.RecoveryValue = &recVal
				curr.UnderwaterDuration = recTime - curr.PeakTime
				episodes = append(episodes, *curr)
			}
			peakVal = v
			peakIdx = i
			peakTime = t
			curr = nil
			continue
		}
		depth := (peakVal - v) / peakVal
		if curr == nil || depth > curr.Depth {
			if curr == nil {
				c := &DrawdownEpisode{
					PeakIndex:   peakIdx,
					PeakTime:    peakTime,
					PeakValue:   peakVal,
					TroughIndex: i,
					TroughTime:  t,
					TroughValue: v,
					Depth:       depth,
				}
				curr = c
			} else {
				curr.TroughIndex = i
				curr.TroughTime = t
				curr.TroughValue = v
				curr.Depth = depth
			}
			if depth > maxDepth {
				maxDepth = depth
			}
		}
	}

	// Terminal unrecovered episode.
	if curr != nil {
		lastIdx := n - 1
		curr.RecoveryIndex = nil
		curr.RecoveryTime = nil
		curr.RecoveryValue = nil
		curr.UnderwaterDuration = times[lastIdx] - curr.PeakTime
		episodes = append(episodes, *curr)
	}

	return DrawdownResult{MaxDepth: maxDepth, Episodes: episodes}, nil
}

// Helper to get depth; not exported.
func currDepth(e *DrawdownEpisode) float64 {
	if e == nil {
		return 0
	}
	return e.Depth
}

func r163Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
