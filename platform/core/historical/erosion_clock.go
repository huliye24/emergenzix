package historical

import "errors"

// ErrUndefined indicates the initial generation is zero or negative.
var ErrUndefined = errors.New("undefined: initial generation <= 0")

// ErrCensored indicates no crossing of the half‑life threshold occurs
// for two consecutive generations.
var ErrCensored = errors.New("censored: no two consecutive generations below half of initial")

// HalfLife reports the first generation where the value is at or below
// half the initial generation value for two consecutive completed generations.
// generations[0] must represent generation‑zero reference and must be > 0.
// The function returns a zero‑based generation index (the same as a
// 1‑based generation number when the baseline is considered generation 0).
// If the initial generation is <= 0, ErrUndefined is returned.
// If no pair of consecutive generations below the half‑limit exists, ErrCensored is returned.
func HalfLife(generations []int) (int, error) {
	if len(generations) == 0 {
		return -1, ErrCensored
	}
	if generations[0] <= 0 {
		return -1, ErrUndefined
	}
	half := generations[0] / 2
	// need at least two generations after baseline to form a pair.
	for i := 1; i+1 < len(generations); i++ {
		if generations[i] <= half && generations[i+1] <= half {
			return i, nil
		}
	}
	return -1, ErrCensored
}
