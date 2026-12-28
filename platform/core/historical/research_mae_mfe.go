package historical

import (
	"errors"
	"math"
	"time"
)

// Direction defines whether the analysis is for long or short positions.
// It accepts "long" or "short" (case‑insensitive). Any other value results in an error.
type Direction string

const (
	// Long represents a bullish entry.
	Long Direction = "long"
	// Short represents a bearish entry.
	Short Direction = "short"
)

// ExcursionResult contains the maximum favorable and adverse excursions
// relative to a reference price for a specific direction.
// Value is expressed as a percentage (e.g., 0.05 for 5%).
// Time is the earliest bar that produced the max excursion.
// Count is the number of bars examined.
// Partial is true when no bars were provided or the input slice was empty.
// Reference is the candle used as starting point; it is retained for debugging.
// The struct is immutable; callers should copy if needed.
type ExcursionResult struct {
	Reference float64
	Direction Direction

	Favourable struct {
		Value float64
		Time  time.Time
		Count int
	}

	Adverse struct {
		Value float64
		Time  time.Time
		Count int
	}

	Partial bool
}

// ComputeExcursions calculates the maximum favorable and adverse price
// excursions for the provided bars relative to the reference price and
// in the given direction. Bars must be in chronological order with
// strictly increasing timestamps.
//
// The function does not modify the input bar slice.
type ExcursionWindow struct {
	Start  time.Time
	Cutoff time.Time
}

func ComputeExcursions(reference float64, dir Direction, bars []Bar, window ...ExcursionWindow) (*ExcursionResult, error) {
	if math.IsNaN(reference) || math.IsInf(reference, 0) || reference <= 0 {
		return nil, errors.New("reference price must be finite and positive")
	}

	if dir != Long && dir != Short {
		return nil, errors.New("direction must be 'long' or 'short'")
	}
	if len(window) > 1 {
		return nil, errors.New("at most one window may be supplied")
	}
	var bounds *ExcursionWindow
	if len(window) == 1 {
		w := window[0]
		if w.Start.IsZero() || w.Cutoff.IsZero() || !w.Start.Before(w.Cutoff) {
			return nil, errors.New("window requires start before cutoff")
		}
		bounds = &w
	}

	res := &ExcursionResult{Reference: reference, Direction: dir}

	if len(bars) == 0 {
		res.Partial = true
		return res, nil
	}

	// Ensure we do not mutate input slice.
	maxFav := -1.0
	maxAdv := -1.0
	var favTime, advTime time.Time
	count := 0
	var previousTime time.Time

	for _, b := range bars {
		// Validate finite OHLC and strictly increasing chronological timestamps.
		if math.IsNaN(b.Open) || math.IsInf(b.Open, 0) || math.IsNaN(b.High) || math.IsInf(b.High, 0) ||
			math.IsNaN(b.Low) || math.IsInf(b.Low, 0) || math.IsNaN(b.Close) || math.IsInf(b.Close, 0) {
			return nil, errors.New("bar contains non-finite OHLC")
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return nil, errors.New("bar high less than low")
		}
		if bounds != nil {
			if !b.Time.After(bounds.Start) {
				return nil, errors.New("bar is not strictly inside the declared post-reference window")
			}
			if b.Time.After(bounds.Cutoff) {
				return nil, errors.New("bar is after the declared cutoff")
			}
		}
		if count > 0 && !b.Time.After(previousTime) {
			return nil, errors.New("bars must be chronological")
		}
		previousTime = b.Time
		count++

		var fav, adv float64
		if dir == Long {
			// Long: high relative to ref, low relative to ref
			fav = math.Round((b.High/reference-1)*100) / 100
			if fav < 0 {
				fav = 0
			}
			adv = math.Round((1-b.Low/reference)*100) / 100
			if adv < 0 {
				adv = 0
			}
		} else { // Short
			fav = math.Round((1-b.Low/reference)*100) / 100
			if fav < 0 {
				fav = 0
			}
			adv = math.Round((b.High/reference-1)*100) / 100
			if adv < 0 {
				adv = 0
			}
		}

		if fav > maxFav {
			maxFav = fav
			favTime = b.Time
		}
		if adv > maxAdv {
			maxAdv = adv
			advTime = b.Time
		}
	}

	res.Favourable.Value = maxFav
	res.Favourable.Time = favTime
	res.Favourable.Count = count

	res.Adverse.Value = maxAdv
	res.Adverse.Time = advTime
	res.Adverse.Count = count

	return res, nil
}

// Helper function to create a new ExcursionResult with zero values.
func newZeroResult(reference float64, dir Direction) *ExcursionResult {
	res := &ExcursionResult{Reference: reference, Direction: dir}
	res.Favourable.Time = time.Time{}
	res.Adverse.Time = time.Time{}
	return res
}
