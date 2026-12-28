package strategy

import (
	"fmt"
	"strings"
)

const c184MaxEvents = 100000
const c184MaxPrice int64 = 1000000000000
const (
	C184Unknown         = "UNKNOWN"
	C184NoDeparture     = "NO_DEPARTURE"
	C184NoRetest        = "NO_RETEST"
	C184ObservedRetests = "OBSERVED_RETESTS"
	C184Invalidated     = "LEVEL_INVALIDATED"
)

// C184Config freezes a level observed at GeneratedAt and known no earlier
// than LevelAvailableAt, observation window/schedule, support (+1, leave
// upward) or resistance (-1, leave downward), integer price ticks, a minimum
// favorable departure and a symmetric touch tolerance. Prices are caller
// synthetic marks, not executable quotes or predictive signals.
type C184Config struct {
	DatasetVersion, Partition, LevelID, PriceUnit, Instrument, Venue, Source                  string
	LevelTicks, GeneratedAt, LevelAvailableAt, Cutoff, MinDepartureTicks, TouchToleranceTicks int64
	Side                                                                                      int
	ExpectedTimes                                                                             []int64 // UTC Unix milliseconds; all marks after level is known
}
type C184Mark struct {
	DatasetVersion, Partition, LevelID, PriceUnit, Instrument, Venue, Source string
	At, AvailableAt, PriceTicks                                              int64
	Known                                                                    bool
}
type C184Touch struct {
	Ordinal                                   int
	EventAt, KnownAt, PriorDeparturePeakTicks int64
	DecayBP                                   int64 // 10000 - floor(current leg peak*10000/first leg peak); negative strengthens
}
type C184Report struct {
	DatasetVersion, Partition, LevelID, PriceUnit, Instrument, Venue, Source, Scope, Status   string
	Cutoff, LevelTicks, GeneratedAt, LevelAvailableAt, MinDepartureTicks, TouchToleranceTicks int64
	Side                                                                                      int
	Expected, Inspected, Valid, Missing, Unexamined, NotDue, Dwelling, DepartureCount         int
	MaxDepartureTicks, FirstDepartureAt, FirstDepartureKnownAt                                int64
	InvalidationAt, InvalidationKnownAt                                                       int64
	Complete                                                                                  bool // complete frozen window or definitive invalidation before omitted suffix
	TerminalInvalidation                                                                      bool
	Touches                                                                                   []C184Touch
}

func c184ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c184Abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// C184LevelLifecycle evaluates the same predeclared price level throughout
// one bounded window. A touch counts only after a qualifying departure;
// consecutive dwell observations are not new touches. A second touch needs
// a new qualifying departure first. Opposite-side move beyond tolerance
// invalidates the level. The prior departure peak of each counted touch is
// compared with the first peak; this is descriptive decay, not alpha or a
// profit claim. Omitted or explicit missing prefix marks stop as UNKNOWN;
// they could hide a departure, touch, or invalidation. Event times are
// retrospective; KnownAt includes the latest availability of all consumed
// observations. No future level generation, execution or market input.
func C184LevelLifecycle(c C184Config, marks []C184Mark) (C184Report, error) {
	fail := func() (C184Report, error) { return C184Report{}, fmt.Errorf("invalid C184 frozen level lifecycle") }
	n := len(c.ExpectedTimes)
	if !c184ID(c.DatasetVersion) || !c184ID(c.Instrument) || !c184ID(c.Venue) || !c184ID(c.Source) || !c184ID(c.LevelID) || !c184ID(c.PriceUnit) || (c.Partition != "SYNTHETIC" && c.Partition != "OFFLINE_DEVELOPMENT") || (c.Side != 1 && c.Side != -1) || c.LevelTicks <= 0 || c.LevelTicks > c184MaxPrice || c.GeneratedAt <= 0 || c.LevelAvailableAt < c.GeneratedAt || c.Cutoff < c.LevelAvailableAt || c.TouchToleranceTicks < 0 || c.MinDepartureTicks <= c.TouchToleranceTicks || c.MinDepartureTicks > c184MaxPrice || n == 0 || n > c184MaxEvents || len(marks) > c184MaxEvents {
		return fail()
	}
	prev := c.LevelAvailableAt
	due := 0
	for _, at := range c.ExpectedTimes {
		if at <= prev {
			return fail()
		}
		prev = at
		if at <= c.Cutoff {
			due++
		}
	}
	prev = c.LevelAvailableAt
	j := 0
	// An as-of report must be identical to physically omitting unseen
	// receipts. The frozen schedule, not future data, defines the denominator.
	visible := make([]C184Mark, 0, len(marks))
	for _, m := range marks {
		if m.AvailableAt > c.Cutoff || (!m.Known && m.AvailableAt == 0 && m.At > c.Cutoff) {
			continue
		}
		if len(visible) >= n {
			return fail()
		}
		if m.DatasetVersion != c.DatasetVersion || m.Partition != c.Partition || m.LevelID != c.LevelID || m.PriceUnit != c.PriceUnit || m.Instrument != c.Instrument || m.Venue != c.Venue || m.Source != c.Source || m.At <= prev || m.At > c.Cutoff {
			return fail()
		}
		for j < n && c.ExpectedTimes[j] < m.At {
			j++
		}
		if j == n || c.ExpectedTimes[j] != m.At {
			return fail()
		}
		j++
		if m.Known {
			if m.PriceTicks <= 0 || m.PriceTicks > c184MaxPrice || m.AvailableAt < m.At || m.AvailableAt > c.Cutoff {
				return fail()
			}
		} else if m.PriceTicks != 0 || m.AvailableAt != 0 {
			return fail()
		}
		prev = m.At
		visible = append(visible, m)
	}
	marks = visible
	r := C184Report{DatasetVersion: c.DatasetVersion, Instrument: c.Instrument, Venue: c.Venue, Source: c.Source, Partition: c.Partition, LevelID: c.LevelID, PriceUnit: c.PriceUnit, Cutoff: c.Cutoff, LevelTicks: c.LevelTicks, GeneratedAt: c.GeneratedAt, LevelAvailableAt: c.LevelAvailableAt, MinDepartureTicks: c.MinDepartureTicks, TouchToleranceTicks: c.TouchToleranceTicks, Side: c.Side, Expected: n, NotDue: n - due, Status: C184NoDeparture, Scope: "SYNTHETIC_FROZEN_LEVEL_DIAGNOSTIC_NOT_TRADABLE_VALIDITY"}
	knownAt := c.LevelAvailableAt
	armed := false
	var peak, firstPeak int64
	j = 0
	for i, at := range c.ExpectedTimes[:due] {
		r.Inspected++
		if j >= len(marks) || marks[j].At != at || !marks[j].Known {
			r.Status = C184Unknown
			r.Missing = 1
			r.Unexamined = due - i - 1
			return r, nil
		}
		m := marks[j]
		j++
		r.Valid++
		if m.AvailableAt > knownAt {
			knownAt = m.AvailableAt
		}
		delta := int64(c.Side) * (m.PriceTicks - c.LevelTicks)
		if delta > r.MaxDepartureTicks {
			r.MaxDepartureTicks = delta
		}
		if delta < -c.TouchToleranceTicks {
			r.Status = C184Invalidated
			r.InvalidationAt = at
			r.InvalidationKnownAt = knownAt
			r.Unexamined = due - i - 1
			r.Complete = true
			r.TerminalInvalidation = true
			return r, nil
		}
		if delta >= c.MinDepartureTicks {
			if !armed {
				armed = true
				peak = delta
				r.DepartureCount++
				if r.FirstDepartureAt == 0 {
					r.FirstDepartureAt = at
					r.FirstDepartureKnownAt = knownAt
				}
			}
			if delta > peak {
				peak = delta
			}
		}
		if c184Abs(delta) <= c.TouchToleranceTicks {
			if !armed {
				r.Dwelling++
				continue
			}
			if firstPeak == 0 {
				firstPeak = peak
			}
			// Bounds: peak <= max price, so signed integer scale fits int64.
			decay := 10000 - peak*10000/firstPeak
			r.Touches = append(r.Touches, C184Touch{len(r.Touches) + 1, at, knownAt, peak, decay})
			armed = false
			peak = 0
		}
	}
	if r.NotDue > 0 {
		r.Status = C184Unknown
		return r, nil
	}
	r.Complete = true
	if r.DepartureCount > 0 {
		r.Status = C184NoRetest
	}
	if len(r.Touches) > 0 {
		r.Status = C184ObservedRetests
	}
	return r, nil
}
