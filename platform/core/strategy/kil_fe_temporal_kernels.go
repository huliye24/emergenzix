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
	Status, Unit                              string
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
type KILFE02Slot struct {
	value       float64
	known, late bool
}
type KILFE02Window struct {
	slots  []KILFE02Slot
	latest int
}

func KILFE02ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func KILFE02Unit(s string) bool {
	return s == "PRICE" || s == "VOLUME" || s == "SERIES" || s == "DIMENSIONLESS"
}
func KILFE02Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func KILFE02UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Unix() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func KILFE02Bad() (KILFE02Result, error) {
	return KILFE02Result{Status: "INVALID"}, errors.New("invalid KILFE02 frozen typed series")
}
func KILFE02Float(x *big.Rat) (float64, bool) {
	v, _ := x.Float64()
	return v, KILFE02Finite(v) && (v != 0 || x.Sign() == 0)
}

// KILFE02Prepare validates the frozen ordered time grid and copies only slots
// visible at cutoff. Future suffix numeric payload is never interpreted.
func KILFE02Prepare(p KILFE02Plan, rows []KILFE02Observation) (KILFE02Window, error) {
	bad := func() (KILFE02Window, error) { return KILFE02Window{}, errors.New("invalid KILFE02 plan/slot") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || !KILFE02ID(id.DatasetVersion) || !KILFE02ID(id.Source) || !KILFE02ID(id.Asset) || !KILFE02ID(id.FeatureID) || !KILFE02Unit(id.Unit) || !KILFE02UTC(p.FrozenAt) || !KILFE02UTC(p.FirstEvent) || !KILFE02UTC(p.Cutoff) || p.FrozenAt.After(p.FirstEvent) || p.Cutoff.Before(p.FrozenAt) || p.Step <= 0 || p.ExpectedSlots < 1 || p.ExpectedSlots > KILFE02MaxSamples || len(rows) > p.ExpectedSlots {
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
	w := KILFE02Window{slots: make([]KILFE02Slot, latest+1), latest: latest}
	prev := -1
	for _, r := range rows {
		if r.Identity != id || !KILFE02UTC(r.EventAt) || r.EventAt.Before(p.FirstEvent) || r.EventAt.UnixNano() > last {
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
		if !KILFE02UTC(r.AvailableAt) || r.AvailableAt.Before(r.EventAt) {
			return bad()
		}
		if i > latest {
			continue
		}
		if r.AvailableAt.After(p.Cutoff) {
			w.slots[i].late = true
			continue
		}
		if !KILFE02Finite(r.Value) {
			return bad()
		}
		w.slots[i] = KILFE02Slot{value: r.Value, known: true}
	}
	return w, nil
}
func KILFE02Range(p KILFE02Plan, w KILFE02Window, offset, count int) (KILFE02Result, []float64) {
	r := KILFE02Result{Status: "UNKNOWN", Unit: p.Identity.Unit, Expected: count}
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
		return KILFE02Bad()
	}
	w, e := KILFE02Prepare(p, rows)
	if e != nil {
		return KILFE02Bad()
	}
	r, v := KILFE02Range(p, w, lag, 1)
	if len(v) == 1 {
		r.Known = true
		r.Value = v[0]
		r.Status = "KNOWN"
	}
	return r, nil
}
func KILFE02Mean(p KILFE02Plan, rows []KILFE02Observation, lookback int) (KILFE02Result, error) {
	if lookback < 1 || lookback > KILFE02MaxLookback {
		return KILFE02Bad()
	}
	w, e := KILFE02Prepare(p, rows)
	if e != nil {
		return KILFE02Bad()
	}
	r, v := KILFE02Range(p, w, 0, lookback)
	if len(v) == 0 {
		return r, nil
	}
	sum := new(big.Rat)
	for _, x := range v {
		sum.Add(sum, new(big.Rat).SetFloat64(x))
	}
	sum.Quo(sum, big.NewRat(int64(len(v)), 1))
	val, ok := KILFE02Float(sum)
	if !ok {
		return KILFE02Bad()
	}
	r.Known = true
	r.Value = val
	r.Status = "KNOWN"
	return r, nil
}
func KILFE02Std(p KILFE02Plan, rows []KILFE02Observation, lookback, ddof int) (KILFE02Result, error) {
	if lookback < 1 || lookback > KILFE02MaxLookback || ddof < 0 || ddof > KILFE02MaxLookback {
		return KILFE02Bad()
	}
	w, e := KILFE02Prepare(p, rows)
	if e != nil {
		return KILFE02Bad()
	}
	r, v := KILFE02Range(p, w, 0, lookback)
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
	if !KILFE02Finite(val) || (val == 0 && center.Sign() != 0) {
		return KILFE02Bad()
	}
	r.Known = true
	r.Value = val
	r.Status = "KNOWN"
	return r, nil
}
func KILFE02SafeDivide(num, den KILFE02Scalar) (KILFE02Result, error) {
	if !KILFE02Unit(num.Unit) || !KILFE02Unit(den.Unit) || (!num.Known && num.Value != 0) || (!den.Known && den.Value != 0) || (num.Known && !KILFE02Finite(num.Value)) || (den.Known && !KILFE02Finite(den.Value)) {
		return KILFE02Bad()
	}
	unit := "DIMENSIONLESS"
	if den.Unit == "DIMENSIONLESS" {
		unit = num.Unit
	} else if num.Unit != den.Unit {
		return KILFE02Bad()
	}
	r := KILFE02Result{Status: "UNKNOWN", Unit: unit, Expected: 2}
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
	v, ok := KILFE02Float(q)
	if !ok {
		return KILFE02Bad()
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
		return KILFE02Bad()
	}
	ar, e := KILFE02Lag(a, x, 0)
	if e != nil {
		return KILFE02Bad()
	}
	br, e := KILFE02Lag(b, y, 0)
	if e != nil {
		return KILFE02Bad()
	}
	r, e := KILFE02SafeDivide(KILFE02Scalar{ar.Unit, ar.Known, ar.Value}, KILFE02Scalar{br.Unit, br.Known, br.Value})
	if e != nil {
		return KILFE02Bad()
	}
	r.EndEvent = ar.EndEvent
	r.Observed = ar.Observed + br.Observed
	r.Missing = ar.Missing + br.Missing
	r.Late = ar.Late + br.Late
	r.Warmup = ar.Warmup + br.Warmup
	return r, nil
}
