package strategy

import (
	"errors"
	"math"
	"strings"
)

const C218MaxRows = 4096
const C218MaxPrice int64 = 1000000000000

type C218Identity struct{ Scope, Dataset, Version, Instrument, PriceSource, RSISource, RSIRecipe, PriceUnit, RSIUnit, TimeUnit string }
type C218Plan struct {
	Identity                              C218Identity
	FrozenAt, FirstEnd, Step, Lag, Cutoff int64
	Count, Lookback                       int
	MinRSIChangeBP                        int64
}
type C218Observation struct {
	Identity                                            C218Identity
	End, PriceAvailableAt, RSIAvailableAt, Close, RSIBP int64
	PriceKnown, RSIKnown                                bool
}
type C218Row struct {
	End, DecisionAt, ReferenceEnd, ReferencePrice, CurrentPrice, ReferenceRSIBP, CurrentRSIBP int64
	PriceKnown, ComparisonKnown                                                               bool
	PriceState, Divergence                                                                    string
}
type C218Report struct {
	Plan                                                                                                                    C218Plan
	Expected, PriceKnown, PriceUnknown, ComparisonKnown, ComparisonUnknown, NewLow, NewHigh, Bullish, Bearish, NoDivergence int
	Rows                                                                                                                    []C218Row
	Status, Economics                                                                                                       string
	TradingPermitted                                                                                                        bool
}

func c218id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

// Synthetic prior-window extreme comparison. RSI is caller-supplied frozen
// indicator receipt (0..10000 BP on 0..100 RSI scale), not independently
// recomputed or source-authenticated. Strict price extreme vs prior closed
// trailing window, tie reference most recent. No future pivot confirmation,
// orders, stop-rule, economic or actual trading claim.
func C218Audit(p C218Plan, rows []C218Observation) (C218Report, error) {
	bad := func() (C218Report, error) { return C218Report{}, errors.New("invalid frozen C218 synthetic evidence") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "INTEGER_PRICE_TICKS" || id.RSIUnit != "RSI_BP_0_10000" || id.TimeUnit != "UTC-ms" || !c218id(id.Dataset) || !c218id(id.Version) || !c218id(id.Instrument) || !c218id(id.PriceSource) || !c218id(id.RSISource) || id.PriceSource == id.RSISource || !c218id(id.RSIRecipe) || p.Step <= 0 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt < 0 || p.FrozenAt > p.FirstEnd-p.Step || p.Count < 2 || p.Count > C218MaxRows || p.Lookback < 1 || p.Lookback >= p.Count || p.Count*p.Lookback > 1000000 || p.Lag < 0 || p.Lag >= p.Step || p.MinRSIChangeBP < 1 || p.MinRSIChangeBP > 10000 || len(rows) > 2*C218MaxRows || int64(p.Count-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return bad()
	}
	last := p.FirstEnd + int64(p.Count-1)*p.Step
	if last > math.MaxInt64-p.Lag || p.Cutoff < last+p.Lag {
		return bad()
	}
	price, rsi := map[int64]int64{}, map[int64]int64{}
	seenP, seenR := map[int64]bool{}, map[int64]bool{}
	for _, v := range rows {
		// Role-specific visibility; unknown placeholders are visible only at zero
		// availability and cannot mask timely role evidence. Post-cutoff payloads
		// are not validated. A known receipt after own decision is ignored.
		hasP := v.PriceKnown || v.PriceAvailableAt != 0 || v.Close != 0
		hasR := v.RSIKnown || v.RSIAvailableAt != 0 || v.RSIBP != 0
		if (!hasP || v.PriceAvailableAt > p.Cutoff) && (!hasR || v.RSIAvailableAt > p.Cutoff) {
			continue
		}
		if v.End > math.MaxInt64-p.Lag {
			return bad()
		}
		d := v.End + p.Lag
		pv := hasP && v.PriceAvailableAt <= d
		rv := hasR && v.RSIAvailableAt <= d
		if !pv && !rv {
			continue
		}
		if v.End < p.FirstEnd || v.End > last || (v.End-p.FirstEnd)%p.Step != 0 {
			return bad()
		}
		if v.Identity.Scope != id.Scope || v.Identity.Dataset != id.Dataset || v.Identity.Version != id.Version || v.Identity.Instrument != id.Instrument || v.Identity.TimeUnit != id.TimeUnit {
			return bad()
		}
		if pv {
			if v.Identity.PriceSource != id.PriceSource || v.Identity.PriceUnit != id.PriceUnit {
				return bad()
			}
			if v.PriceKnown {
				if v.PriceAvailableAt < v.End || v.Close <= 0 || v.Close > C218MaxPrice || seenP[v.End] {
					return bad()
				}
				seenP[v.End] = true
				price[v.End] = v.Close
			} else if v.PriceAvailableAt != 0 || v.Close != 0 {
				return bad()
			}
		}
		if rv {
			if v.Identity.RSISource != id.RSISource || v.Identity.RSIRecipe != id.RSIRecipe || v.Identity.RSIUnit != id.RSIUnit {
				return bad()
			}
			if v.RSIKnown {
				if v.RSIAvailableAt < v.End || v.RSIBP < 0 || v.RSIBP > 10000 || seenR[v.End] {
					return bad()
				}
				seenR[v.End] = true
				rsi[v.End] = v.RSIBP
			} else if v.RSIAvailableAt != 0 || v.RSIBP != 0 {
				return bad()
			}
		}
	}
	out := C218Report{Plan: p, Expected: p.Count - p.Lookback, Status: "SYNTHETIC_DIVERGENCE_ONLY", Economics: "UNKNOWN_NO_EXECUTION_OR_RETURN_MODEL"}
	for i := p.Lookback; i < p.Count; i++ {
		e := p.FirstEnd + int64(i)*p.Step
		q := C218Row{End: e, DecisionAt: e + p.Lag, PriceState: "UNKNOWN", Divergence: "UNKNOWN"}
		x, ok := price[e]
		lo, hi := int64(0), int64(0)
		loAt, hiAt := int64(0), int64(0)
		for j := i - p.Lookback; j < i; j++ {
			k := p.FirstEnd + int64(j)*p.Step
			v, known := price[k]
			if !known {
				ok = false
				continue
			}
			if loAt == 0 || v <= lo {
				lo, loAt = v, k
			}
			if hiAt == 0 || v >= hi {
				hi, hiAt = v, k
			}
		}
		if !ok {
			out.PriceUnknown++
			out.ComparisonUnknown++
			out.Rows = append(out.Rows, q)
			continue
		}
		q.PriceKnown = true
		q.CurrentPrice = x
		out.PriceKnown++
		if x < lo {
			q.PriceState = "NEW_LOW"
			q.ReferenceEnd = loAt
			q.ReferencePrice = lo
			out.NewLow++
		} else if x > hi {
			q.PriceState = "NEW_HIGH"
			q.ReferenceEnd = hiAt
			q.ReferencePrice = hi
			out.NewHigh++
		} else {
			q.PriceState = "NO_PRICE_EXTREME"
			q.ComparisonKnown = true
			q.Divergence = "NO_DIVERGENCE_NO_EXTREME"
			out.ComparisonKnown++
			out.NoDivergence++
			out.Rows = append(out.Rows, q)
			continue
		}
		a, ok1 := rsi[q.ReferenceEnd]
		b, ok2 := rsi[e]
		if !ok1 || !ok2 {
			out.ComparisonUnknown++
			out.Rows = append(out.Rows, q)
			continue
		}
		q.ReferenceRSIBP = a
		q.CurrentRSIBP = b
		q.ComparisonKnown = true
		out.ComparisonKnown++
		q.Divergence = "NO_DIVERGENCE"
		if q.PriceState == "NEW_LOW" && b-a >= p.MinRSIChangeBP {
			q.Divergence = "BULLISH_DIVERGENCE"
			out.Bullish++
		} else if q.PriceState == "NEW_HIGH" && a-b >= p.MinRSIChangeBP {
			q.Divergence = "BEARISH_DIVERGENCE"
			out.Bearish++
		} else {
			out.NoDivergence++
		}
		out.Rows = append(out.Rows, q)
	}
	return out, nil
}
