package historical

import (
	"errors"
	"math"
	"sort"
)

// KILDA08Sample is a data representation of a single knowledge sample.
// The struct is intentionally lightweight: it contains a category, and
// flags indicating whether the sample is valid and whether it represents a
// verified negative hypothesis. A sample that is both Valid and Negative
// is treated as Negative.
//
// The exported name follows the KILDA08 prefix required by the task
// description.
//
// Example:
//  sample := historical.KILDA08Sample{Category:"A", Valid:true, Negative:false}
//
// The struct is used by the planner function below.
//
// NOTE: Only public fields are defined; no unexported fields are needed.
//
// https://go.dev/doc/effective_go#packages

type KILDA08Sample struct {
	Category string
	Valid    bool
	Negative bool
}

// NewKILDA08Sample constructs a KILDA08Sample.
func NewKILDA08Sample(category string, valid bool, negative bool) KILDA08Sample {
	return KILDA08Sample{Category: category, Valid: valid, Negative: negative}
}

// KILDA08PlanQuotas allocates admission quota units for each curriculum
// category based on the provided samples and the global quotaLimit.
//
// The algorithm:
//   1. Validate inputs: quotaLimit > 0, samples non-empty, memory cap.
//   2. Count the number of valid (Valid && !Negative) samples per category.
//   3. If no valid categories -> error.
//   4. Ensure quotaLimit >= number of valid categories (each receives at least 1).
//   5. Proportionally allocate quota by the fraction of valid samples in each
//      category. The allocation is rounded and clamped to the remaining quota.
//   6. If any quota remains due to flooring, distribute one by one over the
//      sorted list of categories to keep deterministic ordering.
//   7. Return the map of category to allocated quota.
//
// Negative samples (Negative==true) are excluded from allocation.
// The function guarantees that the sum of quotas equals quotaLimit. It
// returns an error if constraints cannot be satisfied.
//
// The function is pure and side‑effect free, making it unit testable.

func KILDA08PlanQuotas(samples []KILDA08Sample, quotaLimit int) (map[string]int, error) {
	if len(samples) == 0 {
		return nil, errors.New("no samples provided")
	}
	if quotaLimit <= 0 {
		return nil, errors.New("quota limit must be positive")
	}

	// Enforce a rough memory bound.
	if len(samples) > 1_000_000 {
		return nil, errors.New("sample count exceeds memory limit")
	}

	// Count valid samples per category.
	counts := make(map[string]int)
	for _, s := range samples {
		if s.Valid && !s.Negative {
			counts[s.Category]++
		}
	}

	if len(counts) == 0 {
		return nil, errors.New("no valid samples to allocate")
	}

	if quotaLimit < len(counts) {
		return nil, errors.New("quota limit too low for required categories")
	}

	total := 0
	for _, c := range counts {
		total += c
	}

	// Prepare deterministic ordering.
	cats := make([]string, 0, len(counts))
	for cat := range counts {
		cats = append(cats, cat)
	}
	sort.Strings(cats)

	quotas := make(map[string]int)
	remaining := quotaLimit
	// Initial proportional allocation.
	for _, cat := range cats {
		desired := int(math.Round(float64(counts[cat]) / float64(total) * float64(quotaLimit)))
		if desired < 1 {
			desired = 1
		}
		if desired > remaining {
			desired = remaining
		}
		quotas[cat] = desired
		remaining -= desired
	}

	// Distribute leftover quota.
	for remaining > 0 {
		for _, cat := range cats {
			if remaining == 0 {
				break
			}
			quotas[cat]++
			remaining--
		}
	}

	// Sanity check.
	sum := 0
	for _, v := range quotas {
		sum += v
	}
	if sum != quotaLimit {
		return nil, errors.New("allocated quota does not match limit")
	}

	return quotas, nil
}
