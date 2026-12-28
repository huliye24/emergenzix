package strategy

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	C112MaxIntervals = 100000
	C112MaxBins      = 10000
)

// C112Config freezes one synthetic session, time and price grid, expected
// interval count and reference value-area fraction before session start.
// Times/durations are UTC Unix milliseconds; prices are integer tick indices
// in a single caller-declared tick unit. No inference from OHLC high/low,
// trade counts, or unsampled time is made. This is an explicit engineering
// proxy for time occupancy, not a canonical Market Profile algorithm or an
// independent Alpha. Actual source and registry/holdout review remain gated.
type C112Config struct {
	SourceID, DatasetVersion, Market, PriceTickUnit, TimeUnit, Scope string
	FrozenAt, SessionStart, SessionEnd, Cutoff                       int64
	LowerTick, UpperTickExclusive, BinWidthTicks                     int64
	ValueAreaBP                                                      int64
	ExpectedIntervals                                                int
}

// C112Interval represents a caller-supplied, nonoverlapping interval of known
// price occupancy [Start,End). It is available only at AvailableAt>=End.
// Unknown rows carry no price and have AvailableAt=0. A missing interval
// or unavailable observation does not become zero occupancy or get filled
// from the previous price. Only synthetic fixtures are accepted.
type C112Interval struct {
	SourceID, DatasetVersion, Market, PriceTickUnit, TimeUnit, Scope string
	Start, End, AvailableAt                                          int64
	Known                                                            bool
	PriceTick                                                        int64
}
type C112Bin struct {
	LowerTick, UpperTickExclusive int64
	OccupiedMillis                int64
	Intervals                     int
}
type C112Report struct {
	Config                                                                                                 C112Config
	Status, CostStatus, PerformanceStatus                                                                  string
	ExpectedIntervals, InputIntervals, KnownIntervals, MissingIntervals, LateIntervals                     int
	ExpectedMillis, ObservedMillis, MissingMillis, UnknownIntervalMillis, UncoveredGapMillis, NotDueMillis int64
	// MissingMillis covers the whole frozen session denominator. NotDueMillis
	// is the scheduled time after cutoff (subset of UncoveredGapMillis);
	// no not-due interval count is inferred without a frozen interval roster.
	// InputIntervals counts visible rows only; LateIntervals counts known
	// intervals received after their end but by cutoff, a subset of KnownIntervals.
	// Observed bins are conditional on available input. Full-session POC and
	// value area are intentionally unknown until all declared coverage is known.
	Bins                                                                           []C112Bin
	POCKnown, ValueAreaKnown                                                       bool
	POCLowerTick, POCUpperTickExclusive                                            int64
	POCTieCount                                                                    int
	ValueAreaLowerTick, ValueAreaUpperTickExclusive, ValueAreaMillis, TargetMillis int64
	TradingPermitted                                                               bool
}

func c112ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func c112Validate(c C112Config) (int, error) {
	if c.Scope != "SYNTHETIC_ENGINEERING" || c.TimeUnit != "UTC_UNIX_MS" ||
		!c112ID(c.SourceID) || !c112ID(c.DatasetVersion) || !c112ID(c.Market) || !c112ID(c.PriceTickUnit) ||
		c.FrozenAt <= 0 || c.FrozenAt > c.SessionStart || c.SessionStart <= 0 || c.SessionEnd <= c.SessionStart || c.Cutoff < c.FrozenAt ||
		c.LowerTick <= 0 || c.UpperTickExclusive <= c.LowerTick || c.BinWidthTicks <= 0 ||
		c.ValueAreaBP <= 0 || c.ValueAreaBP > 10000 || c.ExpectedIntervals <= 0 || c.ExpectedIntervals > C112MaxIntervals {
		return 0, fmt.Errorf("C112 invalid frozen synthetic profile config")
	}
	span := c.UpperTickExclusive - c.LowerTick
	if span%c.BinWidthTicks != 0 || span/c.BinWidthTicks < 1 || span/c.BinWidthTicks > C112MaxBins {
		return 0, fmt.Errorf("C112 invalid price bin budget/alignment")
	}
	return int(span / c.BinWidthTicks), nil
}

// CalculateC112TimeProfile counts explicit time occupancy, not traded volume.
// Once full coverage is available, POC is the most occupied bin with ties at
// the lowest tick. Reference value area is a CONTIGUOUS expansion from POC,
// adding the larger adjacent bin, lower tick on ties (including empty bins),
// until at least ceil(totalMillis*ValueAreaBP/10000) milliseconds are covered.
// This documented synthetic convention is not asserted to be the sole market
// profile definition. No orders, P&L, realized risk, fee, funding, slippage,
// real venue data, or position/capital simulation is performed.
func CalculateC112TimeProfile(c C112Config, rows []C112Interval) (C112Report, error) {
	var zero C112Report
	nb, e := c112Validate(c)
	if e != nil {
		return zero, e
	}
	if len(rows) > C112MaxIntervals {
		return zero, fmt.Errorf("C112 input exceeds frozen interval count")
	}
	r := C112Report{Config: c, Status: "UNKNOWN_INCOMPLETE_SESSION", CostStatus: "NOT_EVALUATED_NO_TRADES", PerformanceStatus: "UNKNOWN_NO_EXECUTION",
		ExpectedIntervals: c.ExpectedIntervals, ExpectedMillis: c.SessionEnd - c.SessionStart,
		Bins: make([]C112Bin, nb)}
	for i := range r.Bins {
		lo := c.LowerTick + int64(i)*c.BinWidthTicks
		r.Bins[i] = C112Bin{LowerTick: lo, UpperTickExclusive: lo + c.BinWidthTicks}
	}
	if c.Cutoff < c.SessionEnd {
		at := c.Cutoff
		if at < c.SessionStart {
			at = c.SessionStart
		}
		r.NotDueMillis = c.SessionEnd - at
	}
	prevEnd := c.SessionStart
	var covered int64
	for i, x := range rows {
		// Receipt visibility precedes row metadata/shape validation and
		// coverage accounting. Caller-predeclared missing placeholders have
		// no receipt; only already-ended ones contribute known missing span.
		if x.AvailableAt > c.Cutoff || (!x.Known && x.AvailableAt == 0 && x.End > c.Cutoff) {
			continue
		}
		r.InputIntervals++
		if r.InputIntervals > c.ExpectedIntervals {
			return zero, fmt.Errorf("C112 visible input exceeds frozen interval count")
		}
		if x.Start < prevEnd || x.Start < c.SessionStart || x.End <= x.Start || x.End > c.SessionEnd {
			return zero, fmt.Errorf("C112 interval overlap/outside session at row %d", i)
		}
		prevEnd = x.End
		duration := x.End - x.Start
		// Disjoint in-session intervals imply covered <= session length.
		covered += duration
		identityMatches := x.SourceID == c.SourceID && x.DatasetVersion == c.DatasetVersion && x.Market == c.Market && x.PriceTickUnit == c.PriceTickUnit && x.TimeUnit == c.TimeUnit && x.Scope == c.Scope
		if !x.Known {
			anonymous := x.SourceID == "" && x.DatasetVersion == "" && x.Market == "" && x.PriceTickUnit == "" && x.TimeUnit == "" && x.Scope == ""
			if !anonymous && !identityMatches {
				return zero, fmt.Errorf("C112 missing placeholder identity mismatch at row %d", i)
			}
			if x.AvailableAt != 0 || x.PriceTick != 0 {
				return zero, fmt.Errorf("C112 missing interval carries payload at row %d", i)
			}
			r.UnknownIntervalMillis += duration
			continue
		}
		if x.AvailableAt < x.End {
			return zero, fmt.Errorf("C112 invalid interval availability at row %d", i)
		}
		if !identityMatches {
			return zero, fmt.Errorf("C112 interval identity/unit mismatch at row %d", i)
		}
		if x.PriceTick < c.LowerTick || x.PriceTick >= c.UpperTickExclusive {
			return zero, fmt.Errorf("C112 price outside frozen grid at row %d", i)
		}
		k := int((x.PriceTick - c.LowerTick) / c.BinWidthTicks)
		r.Bins[k].OccupiedMillis += duration
		r.Bins[k].Intervals++
		r.ObservedMillis += duration
		r.KnownIntervals++
		// Delay can only be measured for received, visible observations.
		if x.AvailableAt > x.End {
			r.LateIntervals++
		}
	}
	r.UncoveredGapMillis = r.ExpectedMillis - covered
	r.MissingMillis = r.ExpectedMillis - r.ObservedMillis
	r.MissingIntervals = r.ExpectedIntervals - r.KnownIntervals
	if r.MissingMillis != 0 || r.MissingIntervals != 0 || c.Cutoff < c.SessionEnd || r.ObservedMillis == 0 {
		return r, nil
	}
	r.Status = "COMPLETE_SYNTHETIC_TIME_PROFILE"
	poc := 0
	for i := 1; i < nb; i++ {
		if r.Bins[i].OccupiedMillis > r.Bins[poc].OccupiedMillis {
			poc = i
		}
	}
	for _, b := range r.Bins {
		if b.OccupiedMillis == r.Bins[poc].OccupiedMillis {
			r.POCTieCount++
		}
	}
	r.POCKnown = true
	r.POCLowerTick, r.POCUpperTickExclusive = r.Bins[poc].LowerTick, r.Bins[poc].UpperTickExclusive
	// Split the multiplication to avoid int64 overflow even for huge exact
	// sessions. Each piece is nonnegative and their sum <= observed millis.
	r.TargetMillis = (r.ObservedMillis/10000)*c.ValueAreaBP + ((r.ObservedMillis%10000)*c.ValueAreaBP+9999)/10000
	lo, hi := poc, poc
	mass := r.Bins[poc].OccupiedMillis
	for mass < r.TargetMillis {
		if lo > 0 && (hi+1 == nb || r.Bins[lo-1].OccupiedMillis >= r.Bins[hi+1].OccupiedMillis) {
			lo--
			mass += r.Bins[lo].OccupiedMillis
		} else if hi+1 < nb {
			hi++
			mass += r.Bins[hi].OccupiedMillis
		} else {
			return zero, fmt.Errorf("C112 value-area invariant failed")
		}
	}
	r.ValueAreaKnown = true
	r.ValueAreaLowerTick, r.ValueAreaUpperTickExclusive, r.ValueAreaMillis = r.Bins[lo].LowerTick, r.Bins[hi].UpperTickExclusive, mass
	return r, nil
}
