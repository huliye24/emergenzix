package strategy

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"strings"
)

// Legacy Strategy entry point cannot observe the required fixed second
// market or its actual availability, and therefore emits no decisions.
type T900x365KRAClassicC051 struct{}

func (T900x365KRAClassicC051) ID() string                                          { return "C051" }
func (T900x365KRAClassicC051) Version() int                                        { return 1 }
func (T900x365KRAClassicC051) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }

// C051 is a synthetic two-market confirmation diagnostic, not a canonical
// Dow Theory rule. It compares simultaneous closed interval open/close
// price displacement to a caller-preregistered basis-point threshold.
// Freeze must occur at or before the start of the first observation interval.
const C051MaxRows = 8192
const C051MaxPrice int64 = 1000000000000

type C051Identity struct{ Scope, Dataset, Version, PriceUnit string }
type C051Market struct{ Instrument, Venue, Source string }
type C051Plan struct {
	Identity                                      C051Identity
	A, B                                          C051Market
	FrozenAt, FirstEnd, Step, DecisionLag, Cutoff int64
	Count                                         int
	ThresholdBP                                   int64
}
type C051Bar struct {
	Identity                C051Identity
	Market                  C051Market
	Start, End, AvailableAt int64
	Known                   bool
	Open, Close             int64
}
type C051Row struct {
	End, DecisionAt                                        int64
	ADirection, BDirection, Confirmation, AReason, BReason string
}
type C051Report struct {
	Identity                                                                 C051Identity
	A, B                                                                     C051Market
	FrozenAt, Cutoff, Step, ThresholdBP                                      int64
	Expected, ObservedA, ObservedB, Complete, Unknown, Up, Down, Unconfirmed int
	Rows                                                                     []C051Row
	EconomicStatus                                                           string
}

func c051Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c051Market(m C051Market) bool {
	return c051Token(m.Instrument) && c051Token(m.Venue) && c051Token(m.Source)
}

// EvaluateC051 never substitutes a stale/other market or applies a later
// confirmation retroactively. Known disagreement/weak signal is distinct
// from absent/late evidence. The A-only direction is an explicit comparator.
// No position, fill, risk amount or execution path exists in this diagnostic.
func EvaluateC051(p C051Plan, a, b []C051Bar) (C051Report, error) {
	var z C051Report
	id := p.Identity
	if id.Scope != "SYNTHETIC" || id.PriceUnit != "INTEGER_PRICE_TICKS" || !c051Token(id.Dataset) || !c051Token(id.Version) || !c051Market(p.A) || !c051Market(p.B) || p.A.Instrument == p.B.Instrument || p.FrozenAt < 0 || p.Step <= 0 || p.FirstEnd < p.Step || p.FrozenAt > p.FirstEnd-p.Step || p.FirstEnd%p.Step != 0 || p.Count <= 0 || p.Count > C051MaxRows || p.DecisionLag < 0 || p.DecisionLag >= p.Step || p.ThresholdBP <= 0 || p.ThresholdBP > 10000 || len(a) > p.Count || len(b) > p.Count {
		return z, fmt.Errorf("invalid C051 protocol")
	}
	if int64(p.Count-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return z, fmt.Errorf("event overflow")
	}
	last := p.FirstEnd + int64(p.Count-1)*p.Step
	if p.DecisionLag > math.MaxInt64-last || p.Cutoff < last+p.DecisionLag {
		return z, fmt.Errorf("invalid cutoff")
	}
	index := func(rows []C051Bar, market C051Market) (map[int64]C051Bar, bool) {
		m := map[int64]C051Bar{}
		for _, v := range rows {
			if v.Identity != id || v.Market != market || v.End < p.FirstEnd || v.End > last || (v.End-p.FirstEnd)%p.Step != 0 || v.Start != v.End-p.Step {
				return nil, false
			}
			if _, ok := m[v.End]; ok {
				return nil, false
			}
			m[v.End] = v
		}
		return m, true
	}
	aa, ok := index(a, p.A)
	if !ok {
		return z, fmt.Errorf("invalid market A bars")
	}
	bb, ok := index(b, p.B)
	if !ok {
		return z, fmt.Errorf("invalid market B bars")
	}
	r := C051Report{Identity: id, A: p.A, B: p.B, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Step: p.Step, ThresholdBP: p.ThresholdBP, Expected: p.Count, EconomicStatus: "NOT_EVALUATED_NO_ORDERS_OR_FILL_PATH"}
	get := func(m map[int64]C051Bar, end, decision int64) (string, string, bool) {
		v, ok := m[end]
		if !ok {
			return "UNKNOWN", "MISSING", true
		}
		if !v.Known {
			if v.AvailableAt != 0 || v.Open != 0 || v.Close != 0 {
				return "", "", false
			}
			return "UNKNOWN", "MISSING", true
		}
		if v.AvailableAt < end {
			return "", "", false
		}
		if v.AvailableAt > decision {
			return "UNKNOWN", "LATE", true
		}
		if v.Open <= 0 || v.Open > C051MaxPrice || v.Close <= 0 || v.Close > C051MaxPrice {
			return "", "", false
		}
		delta := v.Close - v.Open
		gate := v.Open * p.ThresholdBP
		if delta > 0 && delta*10000 >= gate {
			return "UP", "THRESHOLD", true
		}
		if delta < 0 && -delta*10000 >= gate {
			return "DOWN", "THRESHOLD", true
		}
		return "WEAK", "BELOW_THRESHOLD", true
	}
	for i := 0; i < p.Count; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		d := end + p.DecisionLag
		x, rx, ok := get(aa, end, d)
		if !ok {
			return z, fmt.Errorf("invalid market A observation")
		}
		y, ry, ok := get(bb, end, d)
		if !ok {
			return z, fmt.Errorf("invalid market B observation")
		}
		q := C051Row{End: end, DecisionAt: d, ADirection: x, BDirection: y, AReason: rx, BReason: ry, Confirmation: "UNKNOWN"}
		if x != "UNKNOWN" {
			r.ObservedA++
		}
		if y != "UNKNOWN" {
			r.ObservedB++
		}
		if x == "UNKNOWN" || y == "UNKNOWN" {
			r.Unknown++
		} else {
			r.Complete++
			if x == y && x == "UP" {
				q.Confirmation = "CONFIRMED_UP"
				r.Up++
			} else if x == y && x == "DOWN" {
				q.Confirmation = "CONFIRMED_DOWN"
				r.Down++
			} else {
				q.Confirmation = "UNCONFIRMED"
				r.Unconfirmed++
			}
		}
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
