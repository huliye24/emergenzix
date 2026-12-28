package strategy

import (
	"errors"
	"math"
	"strings"
)

const C311MaxRows = 4096

type C311Identity struct{ Scope, Dataset, Version, Instrument, Source, PriceUnit, TimeUnit string }
type C311Plan struct {
	Identity                                                   C311Identity
	FrozenAt, FirstEnd, Step, Lag, Cutoff, CrashBP, NearZeroBP int64
	Count                                                      int
}
type C311Mark struct {
	Identity                C311Identity
	End, AvailableAt, Price int64
	Known                   bool
}
type C311Row struct {
	End, DecisionAt, Price, Peak int64
	Known                        bool
	State                        string
}
type C311Report struct {
	Plan                                                               C311Plan
	Expected, Due, NotDue, Known, Unknown, Rejected, PriorStepRejected int
	Rows                                                               []C311Row
	Economics                                                          string
	TradingPermitted                                                   bool
}

func c311token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

// Synthetic long-side exclusion diagnostic: peak drawdown and near-zero relative
// to immutable first mark, sticky once rejected. No executable decision, order,
// claim of exit, realised loss or actual data validation. Integer price ticks.
func C311Replay(p C311Plan, marks []C311Mark) (C311Report, error) {
	bad := func() (C311Report, error) { return C311Report{}, errors.New("invalid C311 synthetic replay") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "INTEGER_PRICE_TICKS" || id.TimeUnit != "UTC-ms" || !c311token(id.Dataset) || !c311token(id.Version) || !c311token(id.Instrument) || !c311token(id.Source) || p.Step <= 0 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt < 0 || p.FrozenAt > p.FirstEnd-p.Step || p.Cutoff < p.FrozenAt || p.Lag < 0 || p.Lag >= p.Step || p.Count < 2 || p.Count > C311MaxRows || len(marks) > 2*C311MaxRows || p.CrashBP < 1 || p.CrashBP > 10000 || p.NearZeroBP < 0 || p.NearZeroBP >= 10000 || int64(p.Count-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return bad()
	}
	last := p.FirstEnd + int64(p.Count-1)*p.Step
	if last > math.MaxInt64-p.Lag {
		return bad()
	}
	m := map[int64]C311Mark{}
	for _, v := range marks {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.End > math.MaxInt64-p.Lag {
			return bad()
		}
		if v.AvailableAt > v.End+p.Lag || v.End+p.Lag > p.Cutoff {
			continue
		}
		if v.End < p.FirstEnd || v.End > last || (v.End-p.FirstEnd)%p.Step != 0 || v.Identity != id {
			return bad()
		}
		if !v.Known {
			if v.Price != 0 || v.AvailableAt != 0 {
				return bad()
			}
			continue
		}
		if _, ok := m[v.End]; ok {
			return bad()
		}
		if v.AvailableAt < v.End || v.Price < 0 || v.Price > 1000000000000 {
			return bad()
		}
		m[v.End] = v
	}
	r := C311Report{Plan: p, Expected: p.Count, Economics: "UNKNOWN_NO_EXECUTION_COST_OR_PORTFOLIO"}
	var initial, peak, prev int64
	complete := true
	rejected := false
	prevKnown := false
	for i := 0; i < p.Count; i++ {
		e := p.FirstEnd + int64(i)*p.Step
		q := C311Row{End: e, DecisionAt: e + p.Lag, State: "NOT_DUE"}
		if q.DecisionAt > p.Cutoff {
			r.NotDue++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Due++
		v, ok := m[e]
		if !ok || !v.Known {
			complete = false
			prevKnown = false
			r.Unknown++
			q.State = "UNKNOWN_NO_NEW_RISK"
			if rejected {
				q.State = "REJECTED_STICKY_MISSING"
				r.Rejected++
			}
			r.Rows = append(r.Rows, q)
			continue
		}
		if i == 0 {
			initial = v.Price
		}
		if v.Price > peak {
			peak = v.Price
		}
		q.Price = v.Price
		q.Peak = peak
		q.Known = true
		r.Known++
		if prevKnown && prev > 0 && (prev-v.Price)*10000 >= prev*p.CrashBP {
			r.PriorStepRejected++
		}
		if v.Price == 0 || (peak > 0 && (peak-v.Price)*10000 >= peak*p.CrashBP) || (initial > 0 && v.Price*10000 <= initial*p.NearZeroBP) {
			rejected = true
		}
		if rejected {
			q.State = "REJECTED_CRASH"
			r.Rejected++
		} else if !complete {
			q.State = "UNKNOWN_NO_NEW_RISK"
		} else {
			q.State = "NO_CRASH_OBSERVED_NOT_ADMISSION"
		}
		prev = v.Price
		prevKnown = true
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
