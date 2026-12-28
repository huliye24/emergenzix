package strategy

import (
	"fmt"
	"strings"
)

// C182 is a synthetic closed-candle direction-consensus diagnostic, not a
// trend proof, historical strategy reconstruction or execution mechanism.
// Times are UTC Unix milliseconds; candle interval is [Start, End).
// Integer prices use a single caller-declared price-tick unit.
const C182M30 int64 = 30 * 60 * 1000
const C182H1 int64 = 2 * C182M30
const C182H4 int64 = 8 * C182M30
const C182MaxDecisions = 4096
const C182MaxPrice int64 = 1000000000000

type C182Identity struct{ Scope, Dataset, Version, Source, Instrument, Venue, PriceUnit string }
type C182Plan struct {
	Identity         C182Identity
	FrozenAt, Cutoff int64
	Decisions        []int64
}
type C182Bar struct {
	Identity                        C182Identity
	Period, Start, End, AvailableAt int64
	Known                           bool
	Open, Close                     int64
}
type C182Frame struct {
	DecisionAt int64
	Bars       []C182Bar
}
type C182PeriodResult struct {
	Period, ExpectedEnd int64
	Direction, Reason   string
}
type C182Decision struct {
	DecisionAt                   int64
	Periods                      [3]C182PeriodResult
	Direction, Reason, Single30M string
}
type C182Report struct {
	Identity                                                                             C182Identity
	FrozenAt, Cutoff                                                                     int64
	Expected, Received, Complete, Unknown, Long, Short, Flat, ExpectedBars, ObservedBars int
	Rows                                                                                 []C182Decision
	EconomicStatus                                                                       string
}

func c182Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

// EvaluateC182 requires the most recent UTC-aligned completed candle at each
// preregistered decision, with actual arrival no later than that decision.
// Missing/late latest bars are UNKNOWN, not a flat consensus or fallback to
// older observations. All known disagreeing or unchanged directions => FLAT.
// 30-minute-only sign is a descriptive comparator, not a fitted baseline.
// No simulated fills, costs or PnL; those remain explicitly unevaluated.
func EvaluateC182(p C182Plan, frames []C182Frame) (C182Report, error) {
	var z C182Report
	id := p.Identity
	if id.Scope != "SYNTHETIC" || id.PriceUnit != "INTEGER_PRICE_TICKS" || !c182Token(id.Dataset) || !c182Token(id.Version) || !c182Token(id.Source) || !c182Token(id.Instrument) || !c182Token(id.Venue) || p.FrozenAt < 0 || p.Cutoff <= p.FrozenAt || len(p.Decisions) == 0 || len(p.Decisions) > C182MaxDecisions || len(frames) > len(p.Decisions) {
		return z, fmt.Errorf("invalid frozen consensus protocol")
	}
	wanted := map[int64]bool{}
	for i, d := range p.Decisions {
		if d <= p.FrozenAt || d > p.Cutoff || d < C182H4 || (i > 0 && d <= p.Decisions[i-1]) {
			return z, fmt.Errorf("invalid decision grid")
		}
		wanted[d] = true
	}
	by := map[int64]C182Frame{}
	for _, f := range frames {
		if !wanted[f.DecisionAt] || len(f.Bars) > 3 {
			return z, fmt.Errorf("extra or oversized frame")
		}
		if _, ok := by[f.DecisionAt]; ok {
			return z, fmt.Errorf("duplicate decision")
		}
		by[f.DecisionAt] = f
	}
	r := C182Report{Identity: id, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Expected: len(p.Decisions), Received: len(frames), ExpectedBars: 3 * len(p.Decisions), EconomicStatus: "NOT_EVALUATED_NO_EXECUTION_OR_FILL_PATH"}
	// All declared arrivals are immutable for the same slot, even when late.
	// Payload is indexed only when actually available; late placeholders are
	// not compared or inspected. Revisions require separate reconciliation.
	declaredArrival := map[[2]int64]int64{}
	seen := map[[2]int64]C182Bar{}
	periods := [3]int64{C182H4, C182H1, C182M30}
	for _, d := range p.Decisions {
		row := C182Decision{DecisionAt: d, Direction: "UNKNOWN", Reason: "MISSING_OR_LATE_PERIOD", Single30M: "UNKNOWN"}
		bars := map[int64]C182Bar{}
		for _, b := range by[d].Bars {
			if b.Identity != id || (b.Period != C182H4 && b.Period != C182H1 && b.Period != C182M30) {
				return z, fmt.Errorf("invalid bar identity or period")
			}
			if _, ok := bars[b.Period]; ok {
				return z, fmt.Errorf("duplicate period")
			}
			bars[b.Period] = b
		}
		known := 0
		for i, period := range periods {
			end := d / period * period
			q := C182PeriodResult{Period: period, ExpectedEnd: end, Direction: "UNKNOWN", Reason: "MISSING"}
			b, ok := bars[period]
			if ok {
				if b.End != end || b.Start != end-period {
					return z, fmt.Errorf("wrong closed-candle slot")
				}
				if !b.Known {
					if b.AvailableAt != 0 || b.Open != 0 || b.Close != 0 {
						return z, fmt.Errorf("missing candle carries payload")
					}
				}
				if b.Known {
					if b.AvailableAt < b.End {
						return z, fmt.Errorf("availability precedes close")
					}
					key := [2]int64{period, end}
					if old, exists := declaredArrival[key]; exists && old != b.AvailableAt {
						return z, fmt.Errorf("conflicting declared candle arrival")
					}
					declaredArrival[key] = b.AvailableAt
					if b.AvailableAt > d {
						q.Reason = "LATE"
					} else {
						if b.Open <= 0 || b.Open > C182MaxPrice || b.Close <= 0 || b.Close > C182MaxPrice {
							return z, fmt.Errorf("invalid price")
						}
						if old, exists := seen[key]; exists && old != b {
							return z, fmt.Errorf("conflicting completed receipt")
						}
						seen[key] = b
						known++
						r.ObservedBars++
						q.Reason = "CLOSED_AVAILABLE"
						q.Direction = "FLAT"
						if b.Close > b.Open {
							q.Direction = "LONG"
						} else if b.Close < b.Open {
							q.Direction = "SHORT"
						}
					}
				}
			}
			row.Periods[i] = q
		}
		row.Single30M = row.Periods[2].Direction
		if known == 3 {
			r.Complete++
			a, b, c := row.Periods[0].Direction, row.Periods[1].Direction, row.Periods[2].Direction
			if a == b && b == c && a == "LONG" {
				row.Direction = "LONG"
				row.Reason = "UNANIMOUS_UP"
				r.Long++
			} else if a == b && b == c && a == "SHORT" {
				row.Direction = "SHORT"
				row.Reason = "UNANIMOUS_DOWN"
				r.Short++
			} else {
				row.Direction = "FLAT"
				row.Reason = "DISAGREEMENT_OR_ZERO"
				r.Flat++
			}
		} else {
			r.Unknown++
		}
		r.Rows = append(r.Rows, row)
	}
	return r, nil
}
