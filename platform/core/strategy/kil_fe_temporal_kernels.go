package strategy

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"time"
)

const KILFE02MaxSamples = 4096
const KILFE02MaxLookback = 64

type KILFE02Identity struct{ Scope, DatasetVersion, Source, Asset, FeatureID, Unit string }
type KILFE02Plan struct {
	Identity                     KILFE02Identity
	FrozenAt, FirstEvent, Cutoff time.Time
	Step                         time.Duration
	ExpectedSlots                int
}
type KILFE02Observation struct {
	Identity             KILFE02Identity
	EventAt, AvailableAt time.Time
	Known                bool
	Value                float64
}
type KILFE02Result struct {
	Status, Unit, Scope                       string
	Known                                     bool
	Value                                     float64
	Expected, Observed, Missing, Late, Warmup int
	EndEvent                                  time.Time
}
type KILFE02Scalar struct {
	Unit  string
	Known bool
	Value float64
}
type kilFE02Slot struct {
	value       float64
	known, late bool
}
type kilFE02Window struct {
	plan   KILFE02Plan // exact plan binding for internal invariant checks
	slots  []kilFE02Slot
	latest int
}

func kilFE02ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func kilFE02Unit(s string) bool {
	return s == "PRICE" || s == "VOLUME" || s == "SERIES" || s == "DIMENSIONLESS"
}
func kilFE02Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func kilFE02UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Unix() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func kilFE02Bad() (KILFE02Result, error) {
	return KILFE02Result{Status: "INVALID"}, errors.New("invalid KILFE02 frozen typed series")
}
func kilFE02Float(x *big.Rat) (float64, bool) {
	v, _ := x.Float64()
	return v, kilFE02Finite(v) && (v != 0 || x.Sign() == 0)
}

// kilFE02Prepare validates the frozen ordered time grid and copies only slots
// visible at cutoff. Future suffix numeric payload is never interpreted.
func kilFE02Prepare(p KILFE02Plan, rows []KILFE02Observation) (kilFE02Window, error) {
	bad := func() (kilFE02Window, error) { return kilFE02Window{}, errors.New("invalid KILFE02 plan/slot") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || !kilFE02ID(id.DatasetVersion) || !kilFE02ID(id.Source) || !kilFE02ID(id.Asset) || !kilFE02ID(id.FeatureID) || !kilFE02Unit(id.Unit) || !kilFE02UTC(p.FrozenAt) || !kilFE02UTC(p.FirstEvent) || !kilFE02UTC(p.Cutoff) || p.FrozenAt.After(p.FirstEvent) || p.Cutoff.Before(p.FrozenAt) || p.Step <= 0 || p.ExpectedSlots < 1 || p.ExpectedSlots > KILFE02MaxSamples || len(rows) > p.ExpectedSlots {
		return bad()
	}
	if int64(p.ExpectedSlots-1) > (math.MaxInt64-p.FirstEvent.UnixNano())/int64(p.Step) {
		return bad()
	}
	last := p.FirstEvent.UnixNano() + int64(p.ExpectedSlots-1)*int64(p.Step)
	latest := -1
	if !p.Cutoff.Before(p.FirstEvent) {
		d := p.Cutoff.UnixNano() - p.FirstEvent.UnixNano()
		idx := d / int64(p.Step)
		if idx >= int64(p.ExpectedSlots) {
			idx = int64(p.ExpectedSlots - 1)
		}
		latest = int(idx)
	}
	w := kilFE02Window{plan: p, slots: make([]kilFE02Slot, latest+1), latest: latest}
	prev := -1
	for _, r := range rows {
		if r.Identity != id || !kilFE02UTC(r.EventAt) || r.EventAt.Before(p.FirstEvent) || r.EventAt.UnixNano() > last {
			return bad()
		}
		delta := r.EventAt.UnixNano() - p.FirstEvent.UnixNano()
		if delta%int64(p.Step) != 0 {
			return bad()
		}
		i := int(delta / int64(p.Step))
		if i <= prev {
			return bad()
		}
		prev = i
		if !r.Known {
			if !r.AvailableAt.IsZero() || r.Value != 0 {
				return bad()
			}
			continue
		}
		if !kilFE02UTC(r.AvailableAt) || r.AvailableAt.Before(r.EventAt) {
			return bad()
		}
		if i > latest {
			continue
		}
		if r.AvailableAt.After(p.Cutoff) {
			w.slots[i].late = true
			continue
		}
		if !kilFE02Finite(r.Value) {
			return bad()
		}
		w.slots[i] = kilFE02Slot{value: r.Value, known: true}
	}
	return w, nil
}
func kilFE02Range(p KILFE02Plan, w kilFE02Window, offset, count int) (KILFE02Result, []float64) {
	if p != w.plan || offset < 0 || offset > KILFE02MaxLookback || count < 1 || count > KILFE02MaxLookback || w.latest < -1 || w.latest >= p.ExpectedSlots || len(w.slots) != w.latest+1 {
		return KILFE02Result{Status: "INVALID"}, nil
	}

	r := KILFE02Result{Status: "UNKNOWN", Unit: p.Identity.Unit, Scope: "FROZEN_TEMPORAL_SLOTS", Expected: count}
	end := w.latest - offset
	if end < 0 {
		r.Warmup = count
		return r, nil
	}
	r.EndEvent = p.FirstEvent.Add(time.Duration(end) * p.Step)
	vals := make([]float64, 0, count)
	for i := end - count + 1; i <= end; i++ {
		if i < 0 {
			r.Warmup++
			continue
		}
		x := w.slots[i]
		if x.known {
			r.Observed++
			vals = append(vals, x.value)
		} else if x.late {
			r.Late++
		} else {
			r.Missing++
		}
	}
	if r.Observed != count {
		return r, nil
	}
	return r, vals
}

// KILFE02Lag selects exact lag slots relative to the latest expected cutoff
// slot, never the latest surviving observation or average age.
func KILFE02Lag(p KILFE02Plan, rows []KILFE02Observation, lag int) (KILFE02Result, error) {
	if lag < 0 || lag > KILFE02MaxLookback {
		return kilFE02Bad()
	}
	w, e := kilFE02Prepare(p, rows)
	if e != nil {
		return kilFE02Bad()
	}
	r, v := kilFE02Range(p, w, lag, 1)
	if len(v) == 1 {
		r.Known = true
		r.Value = v[0]
		r.Status = "KNOWN"
	}
	return r, nil
}
func KILFE02Mean(p KILFE02Plan, rows []KILFE02Observation, lookback int) (KILFE02Result, error) {
	if lookback < 1 || lookback > KILFE02MaxLookback {
		return kilFE02Bad()
	}
	w, e := kilFE02Prepare(p, rows)
	if e != nil {
		return kilFE02Bad()
	}
	r, v := kilFE02Range(p, w, 0, lookback)
	if len(v) == 0 {
		return r, nil
	}
	sum := new(big.Rat)
	for _, x := range v {
		sum.Add(sum, new(big.Rat).SetFloat64(x))
	}
	sum.Quo(sum, big.NewRat(int64(len(v)), 1))
	val, ok := kilFE02Float(sum)
	if !ok {
		return kilFE02Bad()
	}
	r.Known = true
	r.Value = val
	r.Status = "KNOWN"
	return r, nil
}
func KILFE02Std(p KILFE02Plan, rows []KILFE02Observation, lookback, ddof int) (KILFE02Result, error) {
	if lookback < 1 || lookback > KILFE02MaxLookback || ddof < 0 || ddof > KILFE02MaxLookback {
		return kilFE02Bad()
	}
	w, e := kilFE02Prepare(p, rows)
	if e != nil {
		return kilFE02Bad()
	}
	r, v := kilFE02Range(p, w, 0, lookback)
	if len(v) == 0 || lookback <= ddof {
		return r, nil
	}
	sum, squares := new(big.Rat), new(big.Rat)
	for _, x := range v {
		a := new(big.Rat).SetFloat64(x)
		sum.Add(sum, a)
		squares.Add(squares, new(big.Rat).Mul(a, a))
	}
	n := int64(len(v))
	center := new(big.Rat).Sub(new(big.Rat).Mul(squares, big.NewRat(n, 1)), new(big.Rat).Mul(sum, sum))
	center.Quo(center, big.NewRat(n*int64(len(v)-ddof), 1))
	f := new(big.Float).SetPrec(256).SetRat(center)
	f.Sqrt(f)
	val, _ := f.Float64()
	if !kilFE02Finite(val) || (val == 0 && center.Sign() != 0) {
		return kilFE02Bad()
	}
	r.Known = true
	r.Value = val
	r.Status = "KNOWN"
	return r, nil
}

// KILFE02SafeDivide is pure arithmetic on caller-declared scalar values;
// it supplies no temporal, source or availability evidence by itself.
func KILFE02SafeDivide(num, den KILFE02Scalar) (KILFE02Result, error) {
	if !kilFE02Unit(num.Unit) || !kilFE02Unit(den.Unit) || (!num.Known && num.Value != 0) || (!den.Known && den.Value != 0) || (num.Known && !kilFE02Finite(num.Value)) || (den.Known && !kilFE02Finite(den.Value)) {
		return kilFE02Bad()
	}
	unit := "DIMENSIONLESS"
	if den.Unit == "DIMENSIONLESS" {
		unit = num.Unit
	} else if num.Unit != den.Unit {
		return kilFE02Bad()
	}
	r := KILFE02Result{Status: "UNKNOWN", Unit: unit, Scope: "ARITHMETIC_ONLY_NO_TEMPORAL_EVIDENCE", Expected: 2}
	if num.Known {
		r.Observed++
	}
	if den.Known {
		r.Observed++
	}
	r.Missing = 2 - r.Observed
	if !num.Known || !den.Known || den.Value == 0 {
		return r, nil
	}
	q := new(big.Rat).Quo(new(big.Rat).SetFloat64(num.Value), new(big.Rat).SetFloat64(den.Value))
	v, ok := kilFE02Float(q)
	if !ok {
		return kilFE02Bad()
	}
	r.Status = "KNOWN"
	r.Known = true
	r.Value = v
	return r, nil
}

// KILFE02Ratio is exact same-slot division, not a ratio of arbitrary
// independently surviving samples. The adapter must freeze comparable units.
func KILFE02Ratio(a, b KILFE02Plan, x, y []KILFE02Observation) (KILFE02Result, error) {
	if a.Identity.Scope != b.Identity.Scope || a.Identity.Asset != b.Identity.Asset || a.Identity.DatasetVersion != b.Identity.DatasetVersion || a.Identity.Source != b.Identity.Source || !a.FrozenAt.Equal(b.FrozenAt) || !a.FirstEvent.Equal(b.FirstEvent) || !a.Cutoff.Equal(b.Cutoff) || a.Step != b.Step || a.ExpectedSlots != b.ExpectedSlots {
		return kilFE02Bad()
	}
	ar, e := KILFE02Lag(a, x, 0)
	if e != nil {
		return kilFE02Bad()
	}
	br, e := KILFE02Lag(b, y, 0)
	if e != nil {
		return kilFE02Bad()
	}
	r, e := KILFE02SafeDivide(KILFE02Scalar{ar.Unit, ar.Known, ar.Value}, KILFE02Scalar{br.Unit, br.Known, br.Value})
	if e != nil {
		return kilFE02Bad()
	}
	r.Scope = "FROZEN_TEMPORAL_SLOTS"
	r.EndEvent = ar.EndEvent
	r.Observed = ar.Observed + br.Observed
	r.Missing = ar.Missing + br.Missing
	r.Late = ar.Late + br.Late
	r.Warmup = ar.Warmup + br.Warmup
	return r, nil
}
