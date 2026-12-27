package strategy

import "math"

// KILFS04Feature represents a feature with availability constraints.
// AvailableUntil is the latest timestamp the feature could become available.
// Lag is the delay in seconds until the feature is actually usable.
// Horizon is the allowable forward look-back window for static pruning.
// These units are arbitrary but consistent across the logic.
// If any field is negative, it may represent a future requirement, leading
// to an invalid state.

type KILFS04Feature struct {
	// ID uniquely identifies the feature.
	ID string
	// AvailableUntil denotes the maximum timestamp at which the
	// feature could be available. For static analysis it is a
	// concrete value that all dependencies must not exceed.
	AvailableUntil int64
	// Lag indicates how many seconds after AvailableUntil the
	// feature becomes usable. This models publication latency.
	Lag int64
	// Horizon represents how far back in time the algorithm may need data
	// for this feature. A positive horizon is a look‑back window; a
	// negative horizon would be an error for static reasoning.
	Horizon int64
}

// KILFS04AvailabilityResult encapsulates the computed upper bound and the
// validity flag. The UpperBound denotes the furthest historical data
// timestamp required to satisfy all dependencies. If Valid is false, the
// feature set cannot be satisfied given the target timestamp.

type KILFS04AvailabilityResult struct {
	// UpperBound is the maximum historical timestamp required.
	UpperBound int64
	// Valid indicates whether the provided features are satisfiable
	// within the target timestamp. If false, either a feature requires
	// future data (forward label), or an integer overflow would occur.
	Valid bool
}

// KILFS04AvailabilityProof evaluates a set of features against a target
// timestamp and returns the required historical data bound. The algorithm
// follows these rules:
//   - For each feature F, compute end = F.AvailableUntil + F.Lag + F.Horizon.
//   - If end > target or a negative horizon/lag leads to an invalid state,
//     the overall result is invalid.
//   - Integer overflows are detected before addition; an overflow invalidates
//     the set.
//   - The required bound is the maximum of all end values.
func KILFS04AvailabilityProof(features []KILFS04Feature, target int64) KILFS04AvailabilityResult {
	const maxInt = math.MaxInt64
	var maxEnd int64
	for _, f := range features {
		// Negative lag or horizon indicates a forward look; we treat
		// such cases as invalid as they would require future data.
		if f.Lag < 0 || f.Horizon < 0 {
			return KILFS04AvailabilityResult{0, false}
		}
		// Detect overflow: ensure f.AvailableUntil <= maxInt - (f.Lag + f.Horizon)
		sum := f.Lag + f.Horizon
		if sum > maxInt-f.AvailableUntil {
			return KILFS04AvailabilityResult{0, false}
		}
		end := f.AvailableUntil + sum
		if end > target {
			// Forward label: requires data beyond the target.
			return KILFS04AvailabilityResult{0, false}
		}
		if end > maxEnd {
			maxEnd = end
		}
	}
	return KILFS04AvailabilityResult{maxEnd, true}
}
