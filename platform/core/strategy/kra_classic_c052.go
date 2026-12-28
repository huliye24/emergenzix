package strategy

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// C052 is a caller-supplied, synthetic engineering hypothesis: price crossing
// a previously frozen range with volume and then reversing from its high/low.
// It is NOT a canonical Wyckoff formula, evidence of accumulation/distribution,
// a trading signal, or a source of verified returns.
const (
	C052SyntheticScope = "SYNTHETIC_ENGINEERING"
	C052MaxTicks       = 100000
)

// C052Protocol fixes all thresholds and identity before the evaluation window.
// Prices use one declared unit and volume one comparable integer unit. The
// caller is responsible for proving the range was derived only from information
// available at FrozenAt; this primitive does not authenticate data provenance.
// No real TRAIN/DEVELOPMENT/SEALED_TEST data may be supplied until separate
// E0/source/holdout gates have been satisfied.
type C052Protocol struct {
	// ExpectedEvents is the immutable caller-frozen event cohort through Cutoff.
	// Nil retains legacy ordinal evaluation without a bound denominator.
	ExpectedEvents                                   []time.Time
	Scope, FixtureID, Version, PriceUnit, VolumeUnit string
	FrozenAt, Cutoff                                 time.Time
	RangeLow, RangeHigh                              float64
	BreakoutFraction, ReversalFraction               float64
	MinBreakoutVolume                                int64
}

// C052Tick separates the event time and the time the observation became
// available. Known=false explicitly represents a missing observation. Its
// payload (or that of a row after the cutoff) is not inspected.
type C052Tick struct {
	EventAt, AvailableAt time.Time
	Known                bool
	Price                float64
	Volume               int64
}

type C052State string

const (
	C052Unknown            C052State = "UNKNOWN"
	C052Range              C052State = "RANGE"
	C052UnconfirmedOutside C052State = "UNCONFIRMED_OUTSIDE"
	C052UpBreakout         C052State = "UP_BREAKOUT"
	C052DownBreakout       C052State = "DOWN_BREAKOUT"
	C052DistributionProxy  C052State = "DISTRIBUTION_PROXY"
	C052AbsorptionProxy    C052State = "ABSORPTION_PROXY"
)

// C052Row is one classification, with an explicit reason for negative and
// unavailable results. Observed times remain caller metadata, not prices/orders.
type C052Row struct {
	EventAt, AvailableAt time.Time
	State                C052State
	Reason               string
}

// C052Report retains exact counts, including negative/incomplete episodes.
// UpBreakouts+DownBreakouts equals DistributionReversals+AbsorptionReversals+
// ResetWithoutReversal+Interrupted+OpenAtCutoff. Unknown rows remain in the
// expected denominator. No returns, left-tail, drawdown, or costs (fees,
// funding, slippage) are estimated: this primitive simulates no positions or
// fills. Hence PerformanceEvaluated and TradingPermitted are always false.
// A future empirical protocol must independently freeze those assumptions,
// baseline, train/dev/sealed splits and validate source/registry duplication.
type C052Report struct {
	CohortBound                                     bool // false means denominator is only the supplied ordinal rows
	Protocol                                        C052Protocol
	Rows                                            []C052Row
	Status                                          string
	Expected, Valid, Unknown                        int
	RangeRows, UnconfirmedRows                      int
	UpBreakouts, DownBreakouts                      int
	DistributionReversals, AbsorptionReversals      int
	ResetWithoutReversal, Interrupted, OpenAtCutoff int
	PerformanceEvaluated, TradingPermitted          bool
	CostBasis                                       string
}

func c052Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

func c052Token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s
}

// EvaluateC052 scans frozen synthetic observations once, with O(n) bounded
// output and O(1) state. A breakout requires a previously observed in-range
// row (arming the hypothesis), an excursion beyond the predeclared boundary,
// and volume >= MinBreakoutVolume. The boundary is inclusive. A subsequent
// adverse move of at least ReversalFraction from the running extreme records
// exactly one proxy reversal (up=>distribution, down=>absorption). Return
// inside the range without such reversal is a distinct negative result.
// After a reversal the episode is latched until a later in-range observation.
// Missing observations invalidate any open episode and require a new arming
// row; rows unavailable at cutoff cannot alter any already observed state.
// Strictly increasing event times and nondecreasing availability times are
// required; the scan does not reorder or mutate input.
func EvaluateC052(p C052Protocol, ticks []C052Tick) (C052Report, error) {
	var zero C052Report
	if p.Scope != C052SyntheticScope || !c052Token(p.FixtureID) || !c052Token(p.Version) ||
		!c052Token(p.PriceUnit) || !c052Token(p.VolumeUnit) {
		return zero, fmt.Errorf("C052 invalid synthetic scope or fixture/unit identity")
	}
	if p.FrozenAt.IsZero() || p.Cutoff.IsZero() || !p.Cutoff.After(p.FrozenAt) {
		return zero, fmt.Errorf("C052 invalid freeze/cutoff")
	}
	if !c052Finite(p.RangeLow) || !c052Finite(p.RangeHigh) || !(p.RangeLow > 0 && p.RangeLow < p.RangeHigh) ||
		!c052Finite(p.BreakoutFraction) || !(p.BreakoutFraction > 0 && p.BreakoutFraction < 1) ||
		!c052Finite(p.ReversalFraction) || !(p.ReversalFraction > 0 && p.ReversalFraction < 1) ||
		p.MinBreakoutVolume <= 0 {
		return zero, fmt.Errorf("C052 invalid frozen thresholds")
	}
	upBoundary := p.RangeHigh * (1 + p.BreakoutFraction)
	downBoundary := p.RangeLow * (1 - p.BreakoutFraction)
	// Reject overflow and unrepresentable breakout intervals rather than
	// silently collapsing a boundary onto the range or zero.
	if !c052Finite(upBoundary) || !(upBoundary > p.RangeHigh) || !(downBoundary > 0 && downBoundary < p.RangeLow) {
		return zero, fmt.Errorf("C052 breakout boundary not representable")
	}
	if len(ticks) > C052MaxTicks || len(p.ExpectedEvents) > C052MaxTicks {
		return zero, fmt.Errorf("C052 tick budget exceeded")
	}
	cohortBound := p.ExpectedEvents != nil
	var omitted []bool
	if cohortBound {
		if len(p.ExpectedEvents) == 0 || len(ticks) > len(p.ExpectedEvents) {
			return zero, fmt.Errorf("C052 invalid expected cohort")
		}
		validUTC := func(t time.Time) bool {
			return !t.IsZero() && t.Location() == time.UTC && t.Unix() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
		}
		if !validUTC(p.FrozenAt) || !validUTC(p.Cutoff) {
			return zero, fmt.Errorf("C052 invalid frozen UTC")
		}
		p.ExpectedEvents = append([]time.Time(nil), p.ExpectedEvents...)
		aligned := make([]C052Tick, len(p.ExpectedEvents))
		omitted = make([]bool, len(p.ExpectedEvents))
		j := 0
		for i, at := range p.ExpectedEvents {
			if !validUTC(at) || !at.After(p.FrozenAt) || at.After(p.Cutoff) || (i > 0 && !at.After(p.ExpectedEvents[i-1])) {
				return zero, fmt.Errorf("C052 invalid expected event")
			}
			if j < len(ticks) && ticks[j].EventAt.Before(at) {
				return zero, fmt.Errorf("C052 unexpected/out-of-order event")
			}
			if j < len(ticks) && ticks[j].EventAt.Equal(at) {
				if !validUTC(ticks[j].EventAt) || !validUTC(ticks[j].AvailableAt) {
					return zero, fmt.Errorf("C052 invalid UTC observation")
				}
				aligned[i] = ticks[j]
				j++
			} else {
				aligned[i] = C052Tick{EventAt: at}
				omitted[i] = true
			}
		}
		if j != len(ticks) {
			return zero, fmt.Errorf("C052 unexpected/out-of-order event")
		}
		ticks = aligned
	}
	r := C052Report{
		CohortBound: cohortBound,
		Protocol:    p, Rows: make([]C052Row, 0, len(ticks)), Expected: len(ticks),
		Status: "UNKNOWN", CostBasis: "NOT_EVALUATED_NO_TRADES",
	}
	state := C052Unknown
	armed := false
	extreme := 0.0
	var lastEvent, lastAvailable time.Time
	for i, t := range ticks {
		if cohortBound && omitted[i] {
			if state == C052UpBreakout || state == C052DownBreakout {
				r.Interrupted++
			}
			state, armed, extreme = C052Unknown, false, 0
			r.Unknown++
			r.Rows = append(r.Rows, C052Row{EventAt: t.EventAt, State: C052Unknown, Reason: "EXPECTED_EVENT_MISSING"})
			continue
		}
		if t.EventAt.IsZero() || t.AvailableAt.IsZero() ||
			!t.EventAt.After(p.FrozenAt) || t.AvailableAt.Before(t.EventAt) ||
			(i > 0 && (!t.EventAt.After(lastEvent) || t.AvailableAt.Before(lastAvailable))) {
			return zero, fmt.Errorf("C052 invalid event/availability ordering at row %d", i)
		}
		lastEvent, lastAvailable = t.EventAt, t.AvailableAt
		row := C052Row{EventAt: t.EventAt, AvailableAt: t.AvailableAt}
		// No payload inspection or state transition for future/unavailable rows.
		if t.AvailableAt.After(p.Cutoff) {
			// Frozen expected events whose actual arrival is late are missing as of
			// cutoff, not a license to bridge a known episode across the gap.
			if cohortBound {
				if state == C052UpBreakout || state == C052DownBreakout {
					r.Interrupted++
				}
				state, armed, extreme = C052Unknown, false, 0
			}
			row.State, row.Reason = C052Unknown, "AFTER_CUTOFF"
			r.Unknown++
			r.Rows = append(r.Rows, row)
			continue
		}
		if !t.Known {
			if state == C052UpBreakout || state == C052DownBreakout {
				r.Interrupted++
			}
			state, armed, extreme = C052Unknown, false, 0
			row.State, row.Reason = C052Unknown, "MISSING"
			r.Unknown++
			r.Rows = append(r.Rows, row)
			continue
		}
		if !c052Finite(t.Price) || t.Price <= 0 || t.Volume < 0 {
			return zero, fmt.Errorf("C052 invalid known observation at row %d", i)
		}
		r.Valid++
		inRange := t.Price >= p.RangeLow && t.Price <= p.RangeHigh
		reason := ""
		switch state {
		case C052UpBreakout:
			if t.Price > extreme {
				extreme = t.Price
			}
			// Safe finite positive subtraction; no signed/relative division
			// overflow. Require a strictly adverse excursion.
			if t.Price < extreme && extreme-t.Price >= extreme*p.ReversalFraction {
				state, reason = C052DistributionProxy, "ADVERSE_FROM_HIGH"
				r.DistributionReversals++
			} else if inRange {
				state, armed, reason = C052Range, true, "RESET_WITHOUT_REVERSAL"
				r.ResetWithoutReversal++
			} else {
				reason = "UP_EPISODE_OPEN"
			}
		case C052DownBreakout:
			if t.Price < extreme {
				extreme = t.Price
			}
			if t.Price > extreme && t.Price-extreme >= extreme*p.ReversalFraction {
				state, reason = C052AbsorptionProxy, "ADVERSE_FROM_LOW"
				r.AbsorptionReversals++
			} else if inRange {
				state, armed, reason = C052Range, true, "RESET_WITHOUT_REVERSAL"
				r.ResetWithoutReversal++
			} else {
				reason = "DOWN_EPISODE_OPEN"
			}
		case C052DistributionProxy, C052AbsorptionProxy:
			if inRange {
				state, armed, reason = C052Range, true, "REARM_AFTER_REVERSAL"
			} else {
				reason = "REVERSAL_LATCHED"
			}
		default:
			switch {
			case inRange:
				state, armed, reason = C052Range, true, "IN_FROZEN_RANGE"
			case armed && t.Volume >= p.MinBreakoutVolume && t.Price >= upBoundary:
				state, armed, extreme, reason = C052UpBreakout, false, t.Price, "UP_BREAKOUT_CONFIRMED"
				r.UpBreakouts++
			case armed && t.Volume >= p.MinBreakoutVolume && t.Price <= downBoundary:
				state, armed, extreme, reason = C052DownBreakout, false, t.Price, "DOWN_BREAKOUT_CONFIRMED"
				r.DownBreakouts++
			default:
				state, reason = C052UnconfirmedOutside, "OUTSIDE_NOT_CONFIRMED"
			}
		}
		row.State, row.Reason = state, reason
		if state == C052Range {
			r.RangeRows++
		}
		if state == C052UnconfirmedOutside {
			r.UnconfirmedRows++
		}
		r.Rows = append(r.Rows, row)
	}
	if state == C052UpBreakout || state == C052DownBreakout {
		r.OpenAtCutoff = 1
	}
	if r.Valid > 0 {
		if cohortBound {
			r.Status = "OFFLINE_DIAGNOSTIC"
		} else {
			r.Status = "ORDINAL_UNBOUND_DIAGNOSTIC"
		}
	}
	return r, nil
}
