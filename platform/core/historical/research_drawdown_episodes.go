package historical

import (
	"errors"
	"math"
)

// DrawdownEpisode contains details of a single drawdown episode.
// The episode always starts at the peak that existed before the episode began.
// Recovery is the first observation at or above the preceding peak.
// Equal highs refresh the peak timestamp; equal troughs retain the earliest.
// Epoch UTC milliseconds are nonnegative. Underwater duration is elapsed
// peak-to-recovery or peak-to-last observation when censored.
// The Depth is the fractional drop from peak to trough.
// The Episode fields are intentionally simple for ease of use in tests.
//
// Note: indices refer to the position within the original slices.
//
// Time and value values are left unchanged.

type T900x163DrawdownEpisode struct {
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
	Censored           bool
}

// DrawdownResult is the output of AnalyzeDrawdownEpisodes.
// MaxDepth is the maximum depth among all episodes.
// Episodes contains episodes in chronological order.
// If no episodes are found, Episodes is nil.

type T900x163DrawdownResult struct {
	MaxDepth float64
	Episodes []T900x163DrawdownEpisode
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
func T900x163AnalyzeDrawdownEpisodes(times []int64, values []float64) (T900x163DrawdownResult, error) {
	if len(times) != len(values) {
		return T900x163DrawdownResult{}, errors.New("times and values length mismatch")
	}
	n := len(times)
	if n == 0 || n > 1000000 {
		return T900x163DrawdownResult{}, errors.New("invalid sample count")
	}

	// Validation checks.
	for i := 0; i < n; i++ {
		if times[i] < 0 {
			return T900x163DrawdownResult{}, errors.New("negative UTC epoch timestamp")
		}
		if !T900x163drawdownFinite(values[i]) {
			return T900x163DrawdownResult{}, errors.New("non‑finite value encountered")
		}
		if values[i] <= 0 {
			return T900x163DrawdownResult{}, errors.New("non‑positive value encountered")
		}
		if i > 0 {
			if times[i] <= times[i-1] {
				return T900x163DrawdownResult{}, errors.New("timestamps must be strictly increasing")
			}
		}
	}

	// Edge case with one point.
	if n == 1 {
		return T900x163DrawdownResult{MaxDepth: 0, Episodes: nil}, nil
	}

	peakIdx := 0
	peakVal := values[0]
	peakTime := times[0]
	maxDepth := 0.0
	var episodes []T900x163DrawdownEpisode
	var curr *T900x163DrawdownEpisode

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
		if curr == nil || v < curr.TroughValue {
			if curr == nil {
				c := &T900x163DrawdownEpisode{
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
		curr.Censored = true
		episodes = append(episodes, *curr)
	}

	return T900x163DrawdownResult{MaxDepth: maxDepth, Episodes: episodes}, nil
}

// Helper to get depth; not exported.
func T900x163currDepth(e *T900x163DrawdownEpisode) float64 {
	if e == nil {
		return 0
	}
	return e.Depth
}

func T900x163drawdownFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
