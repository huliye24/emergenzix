package strategy

import (
	"math"
	"time"
)

const KRAC054MaxBars = 4096

type T900x369Candle struct {
	Time                   time.Time
	Open, High, Low, Close float64
}

func kraC054Time(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1970 && t.Year() <= 2100
}
func kraC054Price(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 1e-12 && v <= 1e12
}
func kraC054Bar(c T900x369Candle) bool {
	return kraC054Time(c.Time) && kraC054Price(c.Open) && kraC054Price(c.High) && kraC054Price(c.Low) && kraC054Price(c.Close) && c.Low <= c.Open && c.Low <= c.Close && c.High >= c.Open && c.High >= c.Close
}
func kraC054Smooth(c T900x369Candle, prev *T900x369Candle) T900x369Candle {
	o := (c.Open + c.Close) / 2
	if prev != nil {
		o = (prev.Open + prev.Close) / 2
	}
	x := (c.Open + c.High + c.Low + c.Close) / 4
	return T900x369Candle{c.Time, o, math.Max(c.High, math.Max(o, x)), math.Min(c.Low, math.Min(o, x)), x}
}
func kraC054Direction(a, b float64) string {
	if b > a {
		return "UP"
	}
	if b < a {
		return "DOWN"
	}
	return "FLAT"
}

// Compatibility pure transform: caller must have preselected a complete
// contiguous chronology. No source, grid or availability can be inferred.
func T900x369HeikinAshiCalculator(candles []T900x369Candle) []T900x369Candle {
	if len(candles) > KRAC054MaxBars {
		return nil
	}
	out := make([]T900x369Candle, 0, len(candles))
	for i, c := range candles {
		if !kraC054Bar(c) || i > 0 && !c.Time.After(candles[i-1].Time) {
			return nil
		}
		var prev *T900x369Candle
		if i > 0 {
			prev = &out[i-1]
		}
		out = append(out, kraC054Smooth(c, prev))
	}
	return out
}

// Legacy comparator now checks equal identity, exact expected transform
// and lengths before comparison. The first false is not an observation;
// typed Evaluate reports UNKNOWN explicitly.
func T900x369CompareSignals(real, smoothed []T900x369Candle) []bool {
	if len(real) != len(smoothed) || len(real) > KRAC054MaxBars {
		return nil
	}
	expect := T900x369HeikinAshiCalculator(real)
	if expect == nil {
		return nil
	}
	out := make([]bool, len(real))
	for i, v := range expect {
		if smoothed[i] != v {
			return nil
		}
		if i > 0 {
			out[i] = kraC054Direction(real[i-1].Close, real[i].Close) == kraC054Direction(expect[i-1].Close, v.Close)
		}
	}
	return out
}

type KRAC054Plan struct {
	Instrument, Source, Version, PriceUnit, Cohort, Split string
	FirstClose, Cutoff                                    time.Time
	Interval                                              time.Duration
	Expected                                              int
}
type KRAC054Input struct {
	Instrument, Source, Version, PriceUnit, Cohort, Split string
	Candle                                                T900x369Candle
	AvailableAt                                           time.Time
}
type KRAC054Point struct {
	At                                         time.Time
	Raw, Smoothed                              *T900x369Candle
	RawDirection, SmoothedDirection, Agreement string
	Execution                                  string // NO_EXECUTION, never a simulated fill at HA price
}
type KRAC054Report struct {
	Status, Reason, EconomicStatus, Costs, Evidence                                                         string
	Expected, Observed, Missing, Late, RawKnown, SmoothedKnown, Paired, Agree, Disagree, UnknownComparisons int
	Points                                                                                                  []KRAC054Point
	ActualVerified                                                                                          bool
}

func kraC054ID(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == '/') {
			return false
		}
	}
	return true
}

// Evaluate compares same-slot consecutive raw close direction vs HA close
// direction on one frozen synthetic holdout. No assumed executable price,
// entry/exit, fees/funding/slippage or return. A missing recursive input
// makes all later HA values UNKNOWN, not an implicit restart/backfill.
func KRAC054Evaluate(p KRAC054Plan, rows []KRAC054Input) KRAC054Report {
	out := KRAC054Report{Status: "UNKNOWN", Reason: "INCOMPLETE_RECURSION_OR_COMPARISON", EconomicStatus: "UNKNOWN_NO_EXECUTION_OR_ECONOMIC_EVIDENCE", Costs: "UNKNOWN_FEE_FUNDING_SLIPPAGE", Evidence: "CALLER_SYNTHETIC_UNVERIFIED"}
	invalid := func(reason string) KRAC054Report {
		return KRAC054Report{Status: "INVALID", Reason: reason, EconomicStatus: out.EconomicStatus, Costs: out.Costs, Evidence: out.Evidence}
	}
	for _, s := range []string{p.Instrument, p.Source, p.Version, p.PriceUnit, p.Cohort} {
		if !kraC054ID(s) {
			return invalid("INVALID_IDENTITY")
		}
	}
	if p.Split != "SYNTHETIC_HOLDOUT" || !kraC054Time(p.FirstClose) || !kraC054Time(p.Cutoff) || p.Expected < 1 || p.Expected > KRAC054MaxBars || p.Interval < time.Second || p.Interval > 24*time.Hour || len(rows) > p.Expected {
		return invalid("INVALID_PLAN")
	}
	end := p.FirstClose.Add(time.Duration(p.Expected-1) * p.Interval)
	if !kraC054Time(end) || end.After(p.Cutoff) {
		return invalid("INVALID_WINDOW")
	}
	out.Expected = p.Expected
	bySlot := map[int]KRAC054Input{}
	for _, r := range rows {
		t := r.Candle.Time
		if r.Instrument != p.Instrument || r.Source != p.Source || r.Version != p.Version || r.PriceUnit != p.PriceUnit || r.Cohort != p.Cohort || r.Split != p.Split || !kraC054Time(t) || t.Before(p.FirstClose) || t.After(end) || !kraC054Time(r.AvailableAt) || r.AvailableAt.Before(t) {
			return invalid("ROW_IDENTITY_OR_TIME")
		}
		dt := t.Sub(p.FirstClose)
		if dt%p.Interval != 0 {
			return invalid("OFF_GRID")
		}
		i := int(dt / p.Interval)
		if _, ok := bySlot[i]; ok {
			return invalid("DUPLICATE_SLOT")
		}
		bySlot[i] = r
	}
	out.Points = make([]KRAC054Point, p.Expected)
	recursive := true
	var prevRaw, prevHA *T900x369Candle
	for i := 0; i < p.Expected; i++ {
		point := KRAC054Point{At: p.FirstClose.Add(time.Duration(i) * p.Interval), RawDirection: "UNKNOWN", SmoothedDirection: "UNKNOWN", Agreement: "UNKNOWN", Execution: "NO_EXECUTION"}
		r, ok := bySlot[i]
		if !ok {
			out.Missing++
			recursive = false
			prevRaw = nil
			prevHA = nil
		} else {
			out.Observed++
			// A causal comparison at close cannot use data arriving afterward,
			// even when available by the final report cutoff.
			if r.AvailableAt.After(point.At) {
				out.Late++
				recursive = false
				prevRaw = nil
				prevHA = nil
			} else {
				c := r.Candle
				if !kraC054Bar(c) {
					return invalid("INVALID_OHLC")
				}
				point.Raw = &c
				out.RawKnown++
				if prevRaw != nil {
					point.RawDirection = kraC054Direction(prevRaw.Close, c.Close)
				}
				prevRaw = point.Raw
				if recursive {
					ha := kraC054Smooth(c, prevHA)
					point.Smoothed = &ha
					out.SmoothedKnown++
					if prevHA != nil {
						point.SmoothedDirection = kraC054Direction(prevHA.Close, ha.Close)
					}
					prevHA = point.Smoothed
				}
			}
		}
		if point.RawDirection != "UNKNOWN" && point.SmoothedDirection != "UNKNOWN" {
			out.Paired++
			if point.RawDirection == point.SmoothedDirection {
				point.Agreement = "AGREE"
				out.Agree++
			} else {
				point.Agreement = "DISAGREE"
				out.Disagree++
			}
		} else if i > 0 {
			out.UnknownComparisons++
		}
		out.Points[i] = point
	}
	if out.Expected > 1 && out.Paired == out.Expected-1 {
		out.Status = "DESCRIPTIVE_SYNTHETIC_ONLY"
		out.Reason = "NO_SOURCE_OR_PROFITABILITY_CLAIM"
	}
	return out
}
