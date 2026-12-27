package strategy

// LowFreqFilter implements a low–frequency order candidate filter.
// It removes candidates whose activity rate exceeds or equals a configurable
// threshold. The filter is deterministic and pure.
//
// The struct is kept minimal – only the threshold is stored, but the type is
// exported so code outside the strategy package can construct a filter.

// OrderCandidate represents a trading opportunity with a measured
// activity rate. It contains only the fields required by the tests.
//
// The design mirrors the minimal pattern used in the rest of the repo.
// Keeping the type here avoids pulling in any other internal packages.
// It also keeps the tests self‑contained.

type KRAC119OrderCandidate struct {
	Ticker       string
	ActivityRate float64
}

// LowFreqFilter holds the threshold used to decide whether an OrderCandidate
// should be kept or dismissed.
// The zero value is invalid – Use NewLowFreqFilter to construct a filter.
//
// The type is exported to allow usage in other packages.
//
// The implementation is intentionally straightforward to keep the logic
// transparent.

type KRAC119LowFreqFilter struct {
	threshold float64
}

// NewLowFreqFilter creates a LowFreqFilter with the specified threshold.
// The threshold should be a value between 0 and 1; the function does not
// enforce this range because the tests provide valid values.
func KRAC119NewLowFreqFilter(threshold float64) *KRAC119LowFreqFilter {
	return &KRAC119LowFreqFilter{threshold: threshold}
}

// Filter returns two slices: kept holds the candidates whose
// ActivityRate is strictly less than the filter threshold; dismissed holds
// the rest. The function preserves the order of the input slice.
func (f *KRAC119LowFreqFilter) Filter(candidates []KRAC119OrderCandidate) (kept []KRAC119OrderCandidate, dismissed []KRAC119OrderCandidate) {
	if f == nil {
		return nil, nil
	}
	for _, c := range candidates {
		if c.ActivityRate < f.threshold {
			kept = append(kept, c)
		} else {
			dismissed = append(dismissed, c)
		}
	}
	return
}

// String returns a human readable representation of an OrderCandidate.
// It is not used by the tests but is handy for debugging.
func (c KRAC119OrderCandidate) String() string {
	return c.Ticker
}
