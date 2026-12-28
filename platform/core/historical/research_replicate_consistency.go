package historical

import (
	"math"
	"sort"
)

// Replicate represents a single experiment run.
// Fields are kept minimal for audit purposes.

type T900x216Replicate struct {
	ID       string
	Identity string
	Digest   string
	Metrics  map[string]float64
	Config   string
	Seed     int64
	Success  bool
}

// Tolerance defines absolute and relative tolerances for a numeric metric.
// Both Abs and Rel must be nonnegative finite values.
// If either is zero, the corresponding check is ignored.
// The rule is symmetric: a difference is acceptable if |a‑b| <= Abs
// or |a‑b|/max(|a|,|b|) <= Rel.
// Errors are returned if any tolerance value is invalid.

type T900x216Tolerance struct {
	Abs float64
	Rel float64
}

// Summary aggregates audit results across all replicates.
// The counts are deterministic regardless of input order.
// The audit does not modify the input slice.

type T900x216Summary struct {
	ExactDigest      int
	ExactMetrics     int
	WithinTolerance  int
	Conflict         int
	MissingOrFailed  int
	Incomparable     int
	DuplicateID      int
	InvalidTolerance int
}

// audit performs the deterministic read‑only audit.
// It expects at least one replicate; otherwise it returns an empty summary.
// Replicates are first sorted by ID to guarantee deterministic processing.
// Duplicate IDs are counted and subsequent runs are ignored.
// Replicates that are marked unsuccessful are counted as failures.
// For the purpose of the audit, one replicate is chosen as the reference (the first after sorting by ID).
// All other runs are compared against that reference according to the tolerance rules.
func T900x216audit(reps []T900x216Replicate, tolerances map[string]T900x216Tolerance) T900x216Summary {
	if len(reps) == 0 {
		return T900x216Summary{}
	}
	sort.Slice(reps, func(i, j int) bool { return reps[i].ID < reps[j].ID })
	// Handle duplicate IDs
	seen := map[string]bool{}
	dup := 0
	filtered := make([]T900x216Replicate, 0, len(reps))
	for _, r := range reps {
		if seen[r.ID] {
			dup++
			continue
		}
		seen[r.ID] = true
		filtered = append(filtered, r)
	}
	if len(filtered) == 0 {
		return T900x216Summary{DuplicateID: dup}
	}
	// Validate tolerances
	invTol := 0
	for _, t := range tolerances {
		if t.Abs < 0 || t.Rel < 0 || math.IsNaN(t.Abs) || math.IsNaN(t.Rel) || math.IsInf(t.Abs, 0) || math.IsInf(t.Rel, 0) {
			invTol++
		}
	}
	summary := T900x216Summary{DuplicateID: dup, InvalidTolerance: invTol}
	if len(filtered) == 1 {
		return summary
	}
	ref := filtered[0]
	for _, r := range filtered[1:] {
		// Skip incomparable replicates
		if r.Identity != ref.Identity || r.Config != ref.Config || r.Seed != ref.Seed {
			summary.Incomparable++
			continue
		}
		if !r.Success {
			summary.MissingOrFailed++
			continue
		}
		// Numeric comparison
		metricsExact := true
		metricsWithin := true
		for name, v := range ref.Metrics {
			v2, ok := r.Metrics[name]
			if !ok {
				metricsExact = false
				metricsWithin = false
				break
			}
			if t, ok := tolerances[name]; ok {
				if !math.IsNaN(v) && !math.IsInf(v, 0) && !math.IsNaN(v2) && !math.IsInf(v2, 0) {
					diff := math.Abs(v - v2)
					if t.Abs > 0 && diff > t.Abs {
						metricsWithin = false
					}
					base := math.Max(math.Abs(v), math.Abs(v2))
					if base == 0 {
						// both zero
					} else if t.Rel > 0 && diff/base > t.Rel {
						metricsWithin = false
					}
					if diff != 0 {
						metricsExact = false
					}
				} else {
					// Non-finite values are considered outside tolerance
					metricsWithin = false
					metricsExact = false
				}
			} else {
				if v != v2 {
					metricsExact = false
					metricsWithin = false
					break
				}
			}
		}
		// Digest comparison
		digestSame := r.Digest == ref.Digest
		// Count results
		switch {
		case metricsExact && digestSame:
			summary.ExactDigest++
			summary.ExactMetrics++
		case metricsExact && !digestSame:
			summary.Conflict++
		case metricsWithin && digestSame:
			summary.WithinTolerance++
		case metricsWithin && !digestSame:
			summary.WithinTolerance++
		case !metricsWithin:
			summary.Conflict++
		}
	}
	return summary
}

// Audit is exported for tests and other packages.
func T900x216Audit(reps []T900x216Replicate, tolerances map[string]T900x216Tolerance) T900x216Summary {
	return T900x216audit(reps, tolerances)
}
