package historical

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// VolumeBucket represents a price-volume bucket.
// Prices and volumes are stored as floats for deterministic tests.
type VolumeBucket struct {
	Price  float64
	Volume float64
}

// Profile is a slice of VolumeBucket sorted by ascending price.
type Profile []VolumeBucket

// Interval defines a half‑open price range [Start, End).
type Interval struct {
	Start float64
	End   float64
}

// MigrationReport contains overlap rate and LVN intervals.
type MigrationReport struct {
	OverlapRate  float64
	LVNIntervals []Interval
}

// KRAFABIOC323ProfileMigrationLVN performs deterministic analysis of two adjacent historical profiles.
func KRAFABIOC323ProfileMigrationLVN(profile1 Profile, profile2 Profile, tickUnit float64, pocVAHVAL string, cutoffTime time.Time) (MigrationReport, error) {
	if tickUnit <= 0 {
		return MigrationReport{}, fmt.Errorf("tickUnit must be positive")
	}
	if len(profile1) == 0 || len(profile2) == 0 {
		return MigrationReport{}, fmt.Errorf("profiles must not be empty")
	}

	agg1 := make(map[float64]float64)
	total1 := 0.0
	for _, b := range profile1 {
		if b.Price < 0 || b.Volume < 0 {
			return MigrationReport{}, fmt.Errorf("invalid bucket %v", b)
		}
		agg1[b.Price] += b.Volume
		total1 += b.Volume
	}

	agg2 := make(map[float64]float64)
	total2 := 0.0
	for _, b := range profile2 {
		if b.Price < 0 || b.Volume < 0 {
			return MigrationReport{}, fmt.Errorf("invalid bucket %v", b)
		}
		agg2[b.Price] += b.Volume
		total2 += b.Volume
	}

	// overlapping volume at aligned prices
	sharedVol := 0.0
	for price, vol1 := range agg1 {
		aligned := roundToTick(price, tickUnit)
		if vol2, ok := agg2[aligned]; ok && vol2 > 0 {
			if vol1 < vol2 {
				sharedVol += vol1
			} else {
				sharedVol += vol2
			}
		}
	}

	var overlapRate float64
	if total1 > 0 {
		overlapRate = sharedVol / total1
	}

	// LVN detection in profile2
	var lvn []Interval
	if total2 > 0 {
		maxV2 := 0.0
		for _, v := range agg2 {
			if v > maxV2 {
				maxV2 = v
			}
		}
		threshold := 0.1 * maxV2
		// sort profile2 by price
		sorted := make(Profile, len(profile2))
		copy(sorted, profile2)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Price < sorted[j].Price })
		var start *float64
		for _, b := range sorted {
			if b.Volume <= threshold {
				if start == nil {
					s := b.Price
					start = &s
				}
			} else {
				if start != nil {
					lvn = append(lvn, Interval{Start: *start, End: b.Price})
					start = nil
				}
			}
		}
		if start != nil {
			lastPrice := sorted[len(sorted)-1].Price
			lvn = append(lvn, Interval{Start: *start, End: lastPrice + tickUnit})
		}
	}

	return MigrationReport{OverlapRate: overlapRate, LVNIntervals: lvn}, nil
}

func roundToTick(price, tick float64) float64 {
	return math.Round(price/tick) * tick
}
