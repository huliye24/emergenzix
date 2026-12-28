package strategy

import (
	"errors"
	"strings"
)

// C181 compares two caller frozen synthetic past-only level definitions.
// No orders, source strategy reconstruction or empirical profitability.
const C181MaxPrice int64 = 1000000000000
const C181MaxRows = 4096

type C181Identity struct{ Scope, Dataset, Version, Instrument, PriceUnit string }
type C181Plan struct {
	Identity                              C181Identity
	FrozenAt, FirstEnd, Step, Lag, Cutoff int64
	Count, Lookback                       int
}
type C181Bar struct {
	Identity                                 C181Identity
	End, AvailableAt, Open, High, Low, Close int64
	Known                                    bool
}
type C181Row struct {
	End, DecisionAt                                                                     int64
	Known, StabilityKnown                                                               bool
	ExpectedPast, ObservedPast                                                          int
	CloseSupport, CloseResistance, WickSupport, WickResistance, CloseChange, WickChange int64
	Status                                                                              string
}
type C181Report struct {
	Identity                                                                                                                           C181Identity
	InputCount, Lookback, StabilityExpected, Expected, Known, Unknown, StabilityPairs, CloseLessChanged, WickLessChanged, EqualChanges int
	Rows                                                                                                                               []C181Row
	Status, Economics                                                                                                                  string
}

func c181ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c181Abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func C181Compare(p C181Plan, rows []C181Bar) (C181Report, error) {
	bad := func() (C181Report, error) { return C181Report{}, errors.New("invalid C181 frozen synthetic evidence") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "INTEGER_PRICE_TICKS" || !c181ID(id.Dataset) || !c181ID(id.Version) || !c181ID(id.Instrument) || p.Step <= 0 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt < 0 || p.FrozenAt > p.FirstEnd-p.Step || p.Count < 2 || p.Count > C181MaxRows || p.Lookback < 1 || p.Lookback >= p.Count || p.Count*p.Lookback > 1000000 || p.Lag < 0 || p.Lag >= p.Step || len(rows) > C181MaxRows {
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
	by := map[int64]C181Bar{}
	for _, v := range rows {
		// A row not yet available at this report cutoff does not exist in the
		// historical world. Ignore its identity, slot and payload before checks.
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
			if v.AvailableAt != 0 || v.Open != 0 || v.High != 0 || v.Low != 0 || v.Close != 0 {
				return bad()
			}
		} else if v.AvailableAt < v.End || v.AvailableAt > maxTime {
			return bad()
		}
	}
	r := C181Report{Identity: id, InputCount: p.Count, Lookback: p.Lookback, StabilityExpected: p.Count - p.Lookback - 1, Expected: p.Count - p.Lookback, Status: "SYNTHETIC_COMPARISON_ONLY", Economics: "UNKNOWN_NO_EXECUTION_OR_COST_MODEL"}
	for i := p.Lookback; i < p.Count; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		d := end + p.Lag
		q := C181Row{End: end, DecisionAt: d, ExpectedPast: p.Lookback, Status: "UNKNOWN_INCOMPLETE_PAST_WINDOW"}
		ok := true
		for j := i - p.Lookback; j < i; j++ {
			v, exists := by[p.FirstEnd+int64(j)*p.Step]
			if !exists || !v.Known || v.AvailableAt > d {
				ok = false
				continue
			}
			q.ObservedPast++
			if v.Low <= 0 || v.High > C181MaxPrice || v.Low > v.High || v.Open < v.Low || v.Open > v.High || v.Close < v.Low || v.Close > v.High {
				return bad()
			}
			if j == i-p.Lookback {
				q.CloseSupport = v.Close
				q.CloseResistance = v.Close
				q.WickSupport = v.Low
				q.WickResistance = v.High
			} else {
				if v.Close < q.CloseSupport {
					q.CloseSupport = v.Close
				}
				if v.Close > q.CloseResistance {
					q.CloseResistance = v.Close
				}
				if v.Low < q.WickSupport {
					q.WickSupport = v.Low
				}
				if v.High > q.WickResistance {
					q.WickResistance = v.High
				}
			}
		}
		if !ok {
			q.CloseSupport = 0
			q.CloseResistance = 0
			q.WickSupport = 0
			q.WickResistance = 0
			r.Unknown++
		} else {
			q.Known = true
			q.Status = "KNOWN_PAST_ONLY_LEVELS"
			r.Known++
			if len(r.Rows) > 0 && r.Rows[len(r.Rows)-1].Known {
				prior := r.Rows[len(r.Rows)-1]
				q.StabilityKnown = true
				q.CloseChange = c181Abs(q.CloseSupport-prior.CloseSupport) + c181Abs(q.CloseResistance-prior.CloseResistance)
				q.WickChange = c181Abs(q.WickSupport-prior.WickSupport) + c181Abs(q.WickResistance-prior.WickResistance)
				r.StabilityPairs++
				if q.CloseChange < q.WickChange {
					r.CloseLessChanged++
				} else if q.CloseChange > q.WickChange {
					r.WickLessChanged++
				} else {
					r.EqualChanges++
				}
			}
		}
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
