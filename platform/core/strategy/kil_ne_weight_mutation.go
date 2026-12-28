package strategy

import (
	"errors"
	"math"
	"math/rand"
)

// KILNEWeightBound represents finite signed bounds for a weight parameter.
// The zero value is invalid; Min must be <= Max and both must be finite.
type KILNE03KILNEWeightBound struct {
	Min float64
	Max float64
}

// Error values specific to the mutation primitive.
var (
	KILNE03ErrBadLength          = errors.New("parent and bounds length mismatch")
	KILNE03ErrInvalidStep        = errors.New("step must be positive")
	KILNE03ErrNonfiniteBounds    = errors.New("bounds contain non-finite values")
	KILNE03ErrNonfiniteParameter = errors.New("parent contains non-finite values")
	KILNE03ErrBadBounds          = errors.New("bound min greater than max")
)

// KILNEWeightMutation performs a bounded numeric mutation on a frozen genome vector.
// It picks up to `budget` distinct parameter indices at random (based on the supplied
// `seed`) and adjusts each selected value by +/- `step`. Results are clipped to the
// specified bounds for each parameter. The function returns a new slice; the
// original parent remains unchanged.
//
// The function returns a non-nil error in the following situations:
//   - The length of `parent` and `bounds` differ.
//   - `step` is <= 0.
//   - Any bound contains a non-finite value.
//   - Any bound has Min > Max.
//   - Any parent value is non-finite.
//
// On successful mutation, err is nil.
func KILNE03KILNEWeightMutation(parent []float64, bounds []KILNE03KILNEWeightBound, step float64, budget int, seed int64) ([]float64, error) {
	// Validate inputs first.
	if len(parent) != len(bounds) {
		return nil, KILNE03ErrBadLength
	}
	if step <= 0 {
		return nil, KILNE03ErrInvalidStep
	}
	for i, bound := range bounds {
		if math.IsNaN(bound.Min) || math.IsInf(bound.Min, 0) || math.IsNaN(bound.Max) || math.IsInf(bound.Max, 0) {
			return nil, KILNE03ErrNonfiniteBounds
		}
		if bound.Min > bound.Max {
			return nil, KILNE03ErrBadBounds
		}
		_ = i // unused but keep for clarity
	}
	for _, v := range parent {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, KILNE03ErrNonfiniteParameter
		}
	}

	// Create a copy of the parent to mutate.
	mutated := make([]float64, len(parent))
	copy(mutated, parent)

	if len(parent) == 0 || budget <= 0 {
		return mutated, nil
	}

	// Determine indices to consider.
	rng := rand.New(rand.NewSource(seed))
	perm := rng.Perm(len(parent))
	n := 0   // number of mutations applied
	cnt := 0 // indices processed excluding failed attempts
	for _, idx := range perm {
		if n >= budget {
			break
		}
		// Try signed mutation with random sign.
		sign := 1
		if rng.Intn(2) == 0 {
			sign = -1
		}
		orig := mutated[idx]
		proposed := orig + float64(sign)*step
		b := bounds[idx]
		if proposed < b.Min {
			proposed = b.Min
		}
		if proposed > b.Max {
			proposed = b.Max
		}
		if proposed != orig {
			mutated[idx] = proposed
			n++
			continue
		}
		// If same, try opposite sign.
		proposed = orig - float64(sign)*step
		if proposed < b.Min {
			proposed = b.Min
		}
		if proposed > b.Max {
			proposed = b.Max
		}
		if proposed != orig {
			mutated[idx] = proposed
			n++
		}

		cnt++
	}

	return mutated, nil
}
