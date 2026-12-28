package strategy

import (
	"errors"
	"strings"
)

// C188 is frozen synthetic close-confirmation state auditing; no orders.
// A crossing only becomes a confirmed state on its Nth consecutive close.
// A break returning inside/opposite side before confirmation is a failed
// attempt, dated at that observation. Missing or late resets known state,
// never backdates a transition or infers a failed attempt.
const C188MaxRows = 8192
const C188MaxPrice int64 = 1000000000000

type C188Identity struct{ Scope, Dataset, Version, Instrument, PriceUnit string }
type C188Plan struct {
	Identity                                                           C188Identity
	FrozenAt, FirstEnd, Step, Lag, Cutoff, Support, Resistance, Buffer int64
	Count, Confirm, ChopFailures                                       int
}
type C188Bar struct {
	Identity                C188Identity
	End, AvailableAt, Close int64
	Known                   bool
}
type C188Row struct {
	End, DecisionAt              int64
	EvidenceKnown                bool
	Zone, Trend, Event           string
	AttemptLength, FailureStreak int
}
type C188Report struct {
	Identity                                                                                                             C188Identity
	Support, Resistance, Buffer                                                                                          int64
	Confirm, ChopFailures                                                                                                int
	Expected, Observed, Unknown, SupportFailed, ResistanceFailed, FalseUp, FalseDown, TrendSwitches, ChopRows, RangeRows int
	Rows                                                                                                                 []C188Row
	Status, Economics                                                                                                    string
}

func c188ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func C188Audit(p C188Plan, rows []C188Bar) (C188Report, error) {
	bad := func() (C188Report, error) { return C188Report{}, errors.New("invalid C188 frozen synthetic evidence") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "INTEGER_PRICE_TICKS" || !c188ID(id.Dataset) || !c188ID(id.Version) || !c188ID(id.Instrument) || p.Support <= 0 || p.Resistance > C188MaxPrice || p.Resistance <= p.Support || p.Buffer < 0 || p.Buffer >= p.Support || p.Buffer > C188MaxPrice-p.Resistance || p.Step <= 0 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt < 0 || p.FrozenAt > p.FirstEnd-p.Step || p.Count < 2 || p.Count > C188MaxRows || p.Confirm < 2 || p.Confirm > p.Count || p.ChopFailures < 2 || p.ChopFailures > p.Count || p.Lag < 0 || p.Lag >= p.Step || len(rows) > C188MaxRows {
		return bad()
	}
	const maxTime int64 = 253402300799999
	if p.FirstEnd > maxTime || p.Step > (maxTime-p.FirstEnd)/int64(p.Count-1) {
		return bad()
	}
	last := p.FirstEnd + int64(p.Count-1)*p.Step
	if last > maxTime-p.Lag || p.Cutoff < last+p.Lag || p.Cutoff > maxTime {
		return bad()
	}
	by := map[int64]C188Bar{}
	for _, v := range rows {
		// Unavailable-at-cutoff receipts cannot alter the historical report.
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.Identity != id || v.End < p.FirstEnd || v.End > last || (v.End-p.FirstEnd)%p.Step != 0 {
			return bad()
		}
		if _, ok := by[v.End]; ok {
			return bad()
		}
		by[v.End] = v
		if !v.Known {
			if v.AvailableAt != 0 || v.Close != 0 {
				return bad()
			}
		} else if v.AvailableAt < v.End || v.AvailableAt > maxTime {
			return bad()
		}
	}
	r := C188Report{Identity: id, Support: p.Support, Resistance: p.Resistance, Buffer: p.Buffer, Confirm: p.Confirm, ChopFailures: p.ChopFailures, Expected: p.Count, Status: "SYNTHETIC_DIAGNOSTIC_ONLY", Economics: "UNKNOWN_NO_EXECUTION_OR_COST_MODEL"}
	trend := "UNKNOWN"
	attempt, streak, failures := 0, 0, 0
	for i := 0; i < p.Count; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		d := end + p.Lag
		q := C188Row{End: end, DecisionAt: d, Trend: "UNKNOWN", Zone: "UNKNOWN", Event: "UNKNOWN"}
		v, exists := by[end]
		if !exists || !v.Known || v.AvailableAt > d {
			trend = "UNKNOWN"
			attempt = 0
			streak = 0
			failures = 0
			r.Unknown++
			r.Rows = append(r.Rows, q)
			continue
		}
		if v.Close <= 0 || v.Close > C188MaxPrice {
			return bad()
		}
		q.EvidenceKnown = true
		r.Observed++
		zone := 0
		if v.Close < p.Support-p.Buffer {
			zone = -1
			q.Zone = "BELOW_SUPPORT"
		} else if v.Close > p.Resistance+p.Buffer {
			zone = 1
			q.Zone = "ABOVE_RESISTANCE"
		} else {
			q.Zone = "INSIDE_OR_BUFFER"
		}
		q.Event = "NO_NEW_EVENT"
		if attempt != 0 && zone != attempt {
			if attempt == 1 {
				r.FalseUp++
				q.Event = "FAILED_UP_ATTEMPT"
			} else {
				r.FalseDown++
				q.Event = "FAILED_DOWN_ATTEMPT"
			}
			failures++
			attempt = 0
			streak = 0
		}
		if zone == 0 {
			if trend == "UNKNOWN" {
				trend = "RANGE"
			}
			r.RangeRows++
		} else {
			wanted := "UP"
			if zone < 0 {
				wanted = "DOWN"
			}
			if trend != wanted {
				if attempt == zone {
					streak++
				} else {
					attempt = zone
					streak = 1
				}
				if streak >= p.Confirm {
					if trend == "UP" || trend == "DOWN" {
						r.TrendSwitches++
					}
					trend = wanted
					failures = 0
					attempt = 0
					streak = 0
					if zone > 0 {
						r.ResistanceFailed++
						q.Event = "CONFIRMED_RESISTANCE_FAILURE"
					} else {
						r.SupportFailed++
						q.Event = "CONFIRMED_SUPPORT_FAILURE"
					}
				}
			} else {
				attempt = 0
				streak = 0
			}
		}
		q.Trend = trend
		q.AttemptLength = streak
		q.FailureStreak = failures
		if failures >= p.ChopFailures && zone == 0 {
			q.Trend = "CHOP"
			r.ChopRows++
		}
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
