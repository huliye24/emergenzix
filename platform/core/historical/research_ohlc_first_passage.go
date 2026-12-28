package historical

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// HitSide indicates which barrier was touched first, if any.
// +: 0 none, 1 upper, 2 lower, 3 ambiguous.
type T900x189HitSide int

const (
	T900x189HitNone T900x189HitSide = iota
	T900x189HitUpper
	T900x189HitLower
	T900x189HitAmbiguous
)

// PassageResult holds the outcome of the first‑passage scan.
// Index indicates the zero‑based bar index.
// Side indicates the barrier side hit. Values are declared in HitSide.
// Time is the timestamp of the bar where the hit was detected.
// A negative Index indicates no hit in the provided window.
// +: .
type T900x189PassageResult struct {
	Index int
	Side  T900x189HitSide
	Time  time.Time
}

// FirstPassage scans a slice of full OHLC bars in chronological order and
// returns the earliest barrier hit. Bars must be strictly ordered by Time.
// The function rejects bars with an empty slice, non‑finite or inverted
// barriers, bars out of order, or bars with High < Low.
// Observation stops once a bar exceeds the provided cutoff. Bar values are
// not mutated.
//
// If a bar’s Open is outside a barrier, that side is reported immediately
// with no price calculation. If both High >= upper and Low <= lower in the
// same bar, the hit is reported as HitAmbiguous. If only one boundary
// is crossed, the corresponding side is reported.
// If no bar satisfies a hit within the window, the result has Index
// set to -1 and Side HitNone.
func T900x189FirstPassage(bars []Bar, lower, upper float64, cutoff time.Time) (T900x189PassageResult, error) {
	if lower >= upper {
		return T900x189PassageResult{}, errors.New("lower must be strictly less than upper")
	}
	if math.IsNaN(lower) || math.IsNaN(upper) || math.IsInf(lower, 0) || math.IsInf(upper, 0) {
		return T900x189PassageResult{}, errors.New("barriers must be finite numbers")
	}
	if len(bars) == 0 {
		return T900x189PassageResult{}, errors.New("no bars provided")
	}

	prev := time.Time{}
	for i, b := range bars {
		// Ensure chronological order and non‑overlap.
		if !prev.IsZero() && !b.Time.After(prev) {
			return T900x189PassageResult{}, fmt.Errorf("bar %d timestamp not strictly increasing", i)
		}

		if b.High < b.Low {
			return T900x189PassageResult{}, fmt.Errorf("bar %d high < low", i)
		}

		// Stop scanning once the cutoff is passed.
		if b.Time.After(cutoff) {
			break
		}

		// Open‑outside‑barrier check.
		if b.Open < lower {
			return T900x189PassageResult{Index: i, Side: T900x189HitLower, Time: b.Time}, nil
		}
		if b.Open > upper {
			return T900x189PassageResult{Index: i, Side: T900x189HitUpper, Time: b.Time}, nil
		}

		// High/Low based checks.
		upperHit := b.High >= upper
		lowerHit := b.Low <= lower

		if upperHit && lowerHit {
			return T900x189PassageResult{Index: i, Side: T900x189HitAmbiguous, Time: b.Time}, nil
		}
		if upperHit {
			return T900x189PassageResult{Index: i, Side: T900x189HitUpper, Time: b.Time}, nil
		}
		if lowerHit {
			return T900x189PassageResult{Index: i, Side: T900x189HitLower, Time: b.Time}, nil
		}

		prev = b.Time
	}

	return T900x189PassageResult{Index: -1, Side: T900x189HitNone, Time: cutoff}, nil
}
