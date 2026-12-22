package strategy

import (
	"errors"
	"time"
)

// Period represents a time aggregation period.
// It can be used for market horizons such as 1m, 5m, etc.
// Tick and Orderbook are treated as instant horizons.
type Period string

const (
	PeriodMin1      Period = "1m"
	PeriodMin5      Period = "5m"
	PeriodMin15     Period = "15m"
	PeriodHour1     Period = "1h"
	PeriodHour4     Period = "4h"
	PeriodDay1      Period = "1d"
	PeriodTick      Period = "tick"
	PeriodOrderbook Period = "orderbook"
)

// DataManifest represents what data is available in a horizon.
// If Depth <= 0 or Sequence <= 0, the data is considered UNAVAILABLE.
// For simplicity we keep only depth and sequence fields.
// Additional fields can be added as needed.
// It's intentionally minimal and purely for test purposes.

// DataManifest holds catalog of data to be validated.
type DataManifest struct {
	Depth    int   // depth of orderbook snapshot
	Sequence int64 // sequence number of the tick
}

// Horizon represents a unified period with manifesto and timestamps.
// KnownAt is when the data became known,
// ReceivedAt is when the data was received by the system,
// DecisionAt is when a decision based on the data was made.
// Only data that is fully available can lead to a decision.
// A horizon cannot be created with future times.
// If Depth <= 0 or Sequence <= 0, Available() returns false.
// The repository uses half-open intervals [Start, End).
// For tick and orderbook horizons, End equals Start.

type Horizon struct {
	Period     Period
	Symbol     string
	Start      time.Time
	End        time.Time
	KnownAt    time.Time
	ReceivedAt time.Time
	DecisionAt time.Time
	Data       DataManifest
}

// Available reports whether the data manifest indicates availability.
func (h *Horizon) Available() bool {
	if h.Data.Depth > 0 && h.Data.Sequence > 0 {
		return true
	}
	return false
}

// HorizonRegistry stores and validates horizons.
// It enforces constraints defined in the task description.
// For simplicity, this in‑memory registry only supports the basic
// constraints: no future-dated horizons, no missing required fields, no
// overlapping periods for the same symbol, and no late updates that
// override prior decisions.

type HorizonRegistry struct {
	horizons []*Horizon
}

// NewHorizonRegistry creates a new empty registry.
func NewHorizonRegistry() *HorizonRegistry {
	return &HorizonRegistry{horizons: []*Horizon{}}
}

// durationForPeriod returns the duration for common periodic horizons.
// For tick and orderbook, returns zero duration.
func durationForPeriod(p Period) (time.Duration, error) {
	switch p {
	case PeriodMin1:
		return time.Minute, nil
	case PeriodMin5:
		return 5 * time.Minute, nil
	case PeriodMin15:
		return 15 * time.Minute, nil
	case PeriodHour1:
		return time.Hour, nil
	case PeriodHour4:
		return 4 * time.Hour, nil
	case PeriodDay1:
		return 24 * time.Hour, nil
	case PeriodTick, PeriodOrderbook:
		return 0, nil
	default:
		return 0, errors.New("unknown period")
	}
}

var (
	ErrFuture       = errors.New("horizon start time cannot be in the future")
	ErrMissingField = errors.New("one or more required fields are missing or zero")
	ErrOverlap      = errors.New("horizon period overlaps with an existing horizon for the same symbol")
	ErrMixedSymbol  = errors.New("mixed symbol horizons are not allowed within the same period")
	ErrLateDecision = errors.New("late decision cannot overwrite an earlier decision")
)

// Register validates and stores the horizon.  It returns an error if any
// constraint is violated.  The function is idempotent; registering an
// identical horizon (same period, start, and symbol) is a no‑op.
func (r *HorizonRegistry) Register(h *Horizon) error {
	// Canonicalize times to UTC.
	h.Start = h.Start.UTC()
	h.End = h.End.UTC()
	h.KnownAt = h.KnownAt.UTC()
	h.ReceivedAt = h.ReceivedAt.UTC()
	h.DecisionAt = h.DecisionAt.UTC()

	now := time.Now().UTC()
	if h.Start.After(now) {
		return ErrFuture
	}
	if h.KnownAt.IsZero() || h.ReceivedAt.IsZero() || h.DecisionAt.IsZero() {
		return ErrMissingField
	}
	// For non‑tick horizons, ensure duration is left aligned.
	dur, err := durationForPeriod(h.Period)
	if err != nil {
		return err
	}
	if dur > 0 {
		// Ensure start is aligned to period boundary.
		if h.Start.UnixNano()%int64(dur) != 0 {
			return errors.New("horizon start not aligned to period boundary")
		}
		h.End = h.Start.Add(dur)
	} else {
		// tick / orderbook: half‑open window of zero length.
		h.End = h.Start
	}

	// Check for overlaps or mixed symbol horizons for the same period.
	for _, exist := range r.horizons {
		if exist.Period != h.Period {
			continue
		}
		if exist.Symbol != h.Symbol {
			// Mixed symbol horizons are not allowed within the same period.
			return ErrMixedSymbol
		}
		// Idempotent replay of the exact same start/decision is allowed.
		if h.Start.Equal(exist.Start) && h.DecisionAt.Equal(exist.DecisionAt) {
			return nil
		}
		// A late/earlier decision may never rewrite the already recorded one.
		if exist.DecisionAt.After(h.DecisionAt) {
			return ErrLateDecision
		}
		// Overlap check: intervals [start, end)
		if (h.Start.Before(exist.End) && h.End.After(exist.Start)) || h.Start.Equal(exist.Start) {
			return ErrOverlap
		}
	}

	// All checks passed; store horizon.
	r.horizons = append(r.horizons, h)
	return nil
}
