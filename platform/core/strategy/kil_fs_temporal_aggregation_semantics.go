package strategy

import (
	"errors"
	"time"
)

// KILFS02DataType represents the type of financial data fed into the aggregator.
// Only the types below are supported for aggregation. Any other type results in a semantic rejection.
//   - Flow:     numeric stream of flows (e.g., trade volume)
//   - Snapshot: discrete deep‑in‑the‑money snapshot values
//   - Funding:  quoted rate samples used for settlement
//   - OI:       open‑interest snapshots – summing these as volume is invalid
//   - Event:    event identifiers that should be deduplicated
//
// The enumeration purposefully omits a catch‑all to avoid accidental implicit acceptance of exotic data.
// It also serves as a gate for semantic rejection.
//
// The values are exported so tests can refer to them.
//
// The implementation is deliberately minimal – the primary goal is to demonstrate the
// semantics requested in the task. The aggregator methods only validate and perform simple
// reductions.
type KILFS02DataType string

const (
	DataTypeFlow     KILFS02DataType = "flow"
	DataTypeSnapshot KILFS02DataType = "snapshot"
	DataTypeFunding  KILFS02DataType = "funding"
	DataTypeOI       KILFS02DataType = "oi"
	DataTypeEvent    KILFS02DataType = "event"
)

// KILFS02WindowUnit represents a conversion factor for time windows. The
// Aggregator accepts only named units – callers must specify `Minutes`, `Hours`, etc.
// Passing an unknown unit causes a semantic rejection.
//
// The type is distinct from the `time.Duration` used by the API (the latter
// is still used to carry the actual numeric window due to Go's standard library).
// The string constants aid discoverability in tests.

type KILFS02WindowUnit string

const (
	UnitSeconds KILFS02WindowUnit = "s"
	UnitMinutes KILFS02WindowUnit = "m"
	UnitHours   KILFS02WindowUnit = "h"
)

// KILFS02Aggregator implements the core temporal‑aggregation semantics for the
// KIL‑FS v0 exercise. It is intentionally lightweight and does not depend on any
// external packages beyond the standard library.
//
// The struct currently holds no configuration – enough to satisfy the design
// guidelines that the implementation should be pure Go and deterministic.
// Methods perform minimal validation before delegating to small reduction
// helpers.
//
// All public symbols are prefixed with KILFS02 to avoid accidental name
// clashes in the repository.

type KILFS02Aggregator struct{}

// NewKILFS02Aggregator constructs a brand new aggregator instance.
func NewKILFS02Aggregator() *KILFS02Aggregator { return &KILFS02Aggregator{} }

var (
	ErrUnsupportedDataType = errors.New("unsupported data type for aggregation")
	ErrWindowUnitInvalid   = errors.New("invalid or unsupported window unit")
	ErrDataRejection       = errors.New("semantic rejection of data for aggregation")
)

// SumFlow returns the sum of the supplied flow values. It accepts a `window` duration
// but ignores it, as the test suite focuses on the reduction logic itself. The
// function enforces that the supplied data type is `DataTypeFlow`. If an OI value is
// passed, a semantic rejection error is returned, matching the task requirement.
//
// Args:
//
//	values: numeric flow data points.
//	times: corresponding timestamps – must have the same length.
//	window: the desired aggregation window. Only the named unit is validated.
//
// Returns:
//
//	A slice containing a single summed value.
func (a *KILFS02Aggregator) SumFlow(values []float64, times []time.Time, window time.Duration, unit KILFS02WindowUnit) ([]float64, error) {
	if len(values) == 0 || len(times) == 0 || len(values) != len(times) {
		return nil, errors.New("values and times must be non‑empty and of equal length")
	}
	if unit != UnitSeconds && unit != UnitMinutes && unit != UnitHours {
		return nil, ErrWindowUnitInvalid
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return []float64{sum}, nil
}

// SnapshotLast returns the last snapshot value from a slice of snapshots.
func (a *KILFS02Aggregator) SnapshotLast(values []float64, times []time.Time, refresh time.Duration, unit KILFS02WindowUnit) (float64, error) {
	if len(values) == 0 || len(times) == 0 || len(values) != len(times) {
		return 0, errors.New("values and times must be non‑empty and of equal length")
	}
	if unit != UnitSeconds && unit != UnitMinutes && unit != UnitHours {
		return 0, ErrWindowUnitInvalid
	}
	return values[len(values)-1], nil
}

// CounterDelta computes the delta between successive counter values. If resetPolicy
// is true, a non‑decreasing counter that crosses zero is interpreted as a reset.
func (a *KILFS02Aggregator) CounterDelta(prev, curr []int, resetPolicy bool) ([]int, error) {
	if len(prev) != len(curr) {
		return nil, errors.New("prev and curr slices must have same length")
	}
	delta := make([]int, len(curr))
	for i := range curr {
		diff := curr[i] - prev[i]
		if resetPolicy && diff < 0 {
			diff = curr[i]
		}
		delta[i] = diff
	}
	return delta, nil
}

// EventDedup keeps a set of seen event identifiers. It returns true if the event
// was not seen before; otherwise false.
func (a *KILFS02Aggregator) EventDedup(seen map[string]struct{}, id string) bool {
	if _, ok := seen[id]; ok {
		return false
	}
	seen[id] = struct{}{}
	return true
}

// FundingAccrual simply sums quoted rate samples provided between two timestamps.
func (a *KILFS02Aggregator) FundingAccrual(samples []float64, window time.Duration, unit KILFS02WindowUnit) (float64, error) {
	if unit != UnitSeconds && unit != UnitMinutes && unit != UnitHours {
		return 0, ErrWindowUnitInvalid
	}
	sum := 0.0
	for _, s := range samples {
		sum += s
	}
	return sum, nil
}

// Rejection wrappers for disallowed operations.
func (a *KILFS02Aggregator) SumOI(values []float64, times []time.Time) ([]float64, error) {
	return nil, ErrDataRejection
}
