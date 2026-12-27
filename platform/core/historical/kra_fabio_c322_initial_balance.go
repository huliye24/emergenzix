package historical

import (
	"fmt"
	"math"
	"time"
)

// KRAFABIOC322Observation represents a market observation point.
// Both Price and Volume are required, Timestamp is the time the observation was made
// and AvailableAt indicates when this data was actually available to the system.
// If AvailableAt is after the DecisionCutoff, the observation is considered delayed.

type KRAFABIOC322Observation struct {
	Timestamp   time.Time
	Price       float64
	Volume      float64
	AvailableAt time.Time
}

// KRAFABIOC322Session encapsulates a market session anchor with an initial frozen interval.
// The frozen interval is used for early‑resolution decisions and must not be
// mutated after the DecisionCutoff.
//
// The public API is intentionally minimal to keep the contract simple and
// testable.

type KRAFABIOC322Session struct {
	start          time.Time
	end            time.Time
	frozenDuration time.Duration
	cutoff         time.Time
	observations   []KRAFABIOC322Observation
}

// NewKRAFABIOC322Session constructs a new KRAFABIOC322Session. All arguments are required; if they
// are not logically consistent an error is returned.
func NewKRAFABIOC322Session(start, end, cutoff time.Time, frozenDuration time.Duration, obs []KRAFABIOC322Observation) (*KRAFABIOC322Session, error) {
	if !start.Before(end) {
		return nil, KRAFABIOC322ErrInvalidTimeRange
	}
	if cutoff.Before(start) || cutoff.After(end) {
		return nil, KRAFABIOC322ErrInvalidCutoff
	}
	// Copied observations for immutability.
	obsCopy := make([]KRAFABIOC322Observation, len(obs))
	copy(obsCopy, obs)
	return &KRAFABIOC322Session{start: start, end: end, cutoff: cutoff, frozenDuration: frozenDuration, observations: obsCopy}, nil
}

// Errors returned by minimal validations.
var (
	KRAFABIOC322ErrInvalidTimeRange = fmt.Errorf("session start must be before end")
	KRAFABIOC322ErrInvalidCutoff    = fmt.Errorf("decision cutoff must be within the session bounds")
)

// FrozenRange returns the session’s frozen interval [start, frozenEnd).
func (s *KRAFABIOC322Session) FrozenRange() (time.Time, time.Time) {
	frozenEnd := s.start.Add(s.frozenDuration)
	if frozenEnd.After(s.end) {
		frozenEnd = s.end
	}
	return s.start, frozenEnd
}

// CoveragePct returns the percentage of observations that were available before
// the DecisionCutoff.
func (s *KRAFABIOC322Session) CoveragePct() float64 {
	if len(s.observations) == 0 {
		return 0
	}
	available := 0
	for _, o := range s.observations {
		// Only consider observations within the session bounds.
		if o.Timestamp.Before(s.start) || !o.Timestamp.Before(s.end) {
			continue
		}
		if !o.AvailableAt.After(s.cutoff) {
			available++
		}
	}
	return float64(available) / float64(len(s.observations)) * 100
}

// MinMax returns the minimum and maximum price observed within the session time
// bounds. If no observations exist in range, the zero values are NaN.
func (s *KRAFABIOC322Session) MinMax() (float64, float64) {
	min := math.Inf(+1)
	max := math.Inf(-1)
	found := false
	for _, o := range s.observations {
		if o.Timestamp.Before(s.start) || !o.Timestamp.Before(s.end) {
			continue
		}
		if o.Price < min {
			min = o.Price
		}
		if o.Price > max {
			max = o.Price
		}
		found = true
	}
	if !found {
		return math.NaN(), math.NaN()
	}
	return min, max
}

// State represents whether the session data is considered valid. Any missing
// or out‑of‑range observations results in "UNKNOWN".
func (s *KRAFABIOC322Session) State() string {
	if len(s.observations) == 0 {
		return "UNKNOWN"
	}
	// A minimal validity check is that at least one observation lies inside
	// the session bounds.
	for _, o := range s.observations {
		if !o.Timestamp.Before(s.start) && o.Timestamp.Before(s.end) {
			return "VALID"
		}
	}
	return "UNKNOWN"
}

// Summary returns a human‑readable snapshot of the session state. It is
// implemented for debugging and simple output.
func (s *KRAFABIOC322Session) Summary() string {
	min, max := s.MinMax()
	coverage := s.CoveragePct()
	return fmt.Sprintf("min=%.2f max=%.2f coverage=%.2f%% state=%s", min, max, coverage, s.State())
}
