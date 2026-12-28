package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"reflect"
	"testing"
)

func c022Fixture() (C022Plan, []C022Bar) {
	id := C022Identity{"SYNTHETIC_OFFLINE", "fixture", "1", "BTC", "V", "S", "INTEGER_PRICE_TICKS", "UTC-ms"}
	p := C022Plan{id, 0, 10, 10, 1, 61, 6, 2, 30}
	rows := []C022Bar{}
	for i, x := range [][3]int64{{10, 8, 9}, {12, 5, 6}, {20, 18, 19}, {21, 19, 20}, {19, 17, 18}, {18, 16, 17}} {
		end := int64(i+1) * 10
		rows = append(rows, C022Bar{id, end - 10, end, end, x[2], x[0], x[1], x[2], true})
	}
	return p, rows
}
func c022near(a, b float64) bool { return math.Abs(a-b) < 1e-10 }
func TestC022WilderReference(t *testing.T) {
	p, v := c022Fixture()
	r, e := C022Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	a, b, c, d := r.Rows[1], r.Rows[2], r.Rows[3], r.Rows[4]
	if a.TrueRange != 7 || a.PositiveDM != 0 || a.NegativeDM != 3 || a.DMIKnown || b.TrueRange != 14 || b.PositiveDM != 8 || b.NegativeDM != 0 || !b.DMIKnown || b.ADXKnown || !c022near(b.PositiveDI, 800./21) || !c022near(b.NegativeDI, 300./21) || !c022near(b.DX, 500./11) || !c.ADXKnown || !c022near(c.ADX, (500./11+700./13)/2) || !c022near(d.ADX, ((500./11+700./13)/2+100./21)/2) || d.Direction != "DOWN" || d.Strength != "WEAK" || r.DMICount != 4 || r.ADXCount != 3 {
		t.Fatal(r)
	}
}
func TestC022ZeroMirrorAndTie(t *testing.T) {
	p, v := c022Fixture()
	r, e := C022Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	for i := range v {
		a, b := v[i].High, v[i].Low
		v[i].High = 100 - b
		v[i].Low = 100 - a
		v[i].Close = 100 - v[i].Close
		v[i].Open = v[i].Close
	}
	q, e := C022Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	for i, a := range r.Rows {
		b := q.Rows[i]
		if a.DMIKnown && (!c022near(a.PositiveDI, b.NegativeDI) || !c022near(a.NegativeDI, b.PositiveDI) || !c022near(a.ADX, b.ADX)) {
			t.Fatal(a, b)
		}
	}
	p, v = c022Fixture()
	for i := range v {
		v[i].High = 10
		v[i].Low = 10
		v[i].Close = 10
		v[i].Open = 10
	}
	q, e = C022Audit(p, v)
	if e != nil || q.Rows[2].ADXKnown || !q.Rows[3].ADXKnown || q.Rows[3].ADX != 0 || q.Rows[3].Direction != "NEUTRAL" || q.Rows[3].Strength != "WEAK" {
		t.Fatal(q, e)
	}
	p, v = c022Fixture()
	v[1].High = 12
	v[1].Low = 6
	v[1].Close = 9
	v[1].Open = 9
	q, e = C022Audit(p, v)
	if e != nil || q.Rows[1].PositiveDM != 0 || q.Rows[1].NegativeDM != 0 {
		t.Fatal(q, e)
	}
}
func TestC022PITGapFutureAndInvalid(t *testing.T) {
	p, v := c022Fixture()
	v[2].AvailableAt = 32
	v[2].High = -1
	r, e := C022Audit(p, v)
	if e != nil || r.Unknown != 1 || r.Rows[2].Evidence != "LATE" || r.Rows[3].MovementKnown || r.Rows[5].ADXKnown {
		t.Fatal(r, e)
	}
	v[2].High = 999
	q, e := C022Audit(p, v)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	p, v = c022Fixture()
	before := append([]C022Bar(nil), v...)
	r, e = C022Audit(p, v)
	if e != nil || !reflect.DeepEqual(v, before) {
		t.Fatal(r, e)
	}
	v[0], v[5] = v[5], v[0]
	q, e = C022Audit(p, v)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(q, e)
	}
	q, e = C022Audit(p, append(v, C022Bar{Identity: C022Identity{Scope: "WRONG"}, End: -1, AvailableAt: 62, High: -1}))
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(q, e)
	}
	for _, mut := range []func(*C022Plan, []C022Bar){func(p *C022Plan, v []C022Bar) { p.FrozenAt = 1 }, func(p *C022Plan, v []C022Bar) {
		p.Identity.TimeUnit = "SECONDS"
		for i := range v {
			v[i].Identity = p.Identity
		}
	}, func(p *C022Plan, v []C022Bar) { v[0].AvailableAt = 9 }, func(p *C022Plan, v []C022Bar) { v[0].High = 1 }, func(p *C022Plan, v []C022Bar) { p.Period = math.MaxInt }, func(p *C022Plan, v []C022Bar) { v[1] = v[0] }} {
		p, v = c022Fixture()
		mut(&p, v)
		if q, e = C022Audit(p, v); e == nil {
			t.Fatal(q)
		}
	}
}
func TestT900x337ReviewerUsesLatestBars(t *testing.T) {
	p := []domain.Bar{{High: 11, Low: 9, Close: 10}, {High: 12, Low: 10, Close: 11}, {High: 13, Low: 11, Close: 12}, {High: 14, Low: 12, Close: 13}}
	q := append(append([]domain.Bar(nil), p...), domain.Bar{High: 13, Low: 11, Close: 12}, domain.Bar{High: 12, Low: 10, Close: 11})
	if T900x337ADX(p, 2) != 100 || T900x337ADX(q, 2) >= 100 {
		t.Fatal(T900x337ADX(p, 2), T900x337ADX(q, 2))
	}
}
func TestT900x337ReviewerWarmup(t *testing.T) {
	v := []domain.Bar{{High: 11, Low: 9, Close: 10}}
	for _, p := range []int{0, -1, 2, math.MaxInt} {
		if !math.IsNaN(T900x337ADX(v, p)) || T900x337TrendStrength(v, p) != "UNKNOWN" {
			t.Fatal(p)
		}
	}
	v = append(v, domain.Bar{High: math.Inf(1), Low: 1, Close: 3})
	if !math.IsNaN(T900x337ADX(v, 1)) {
		t.Fatal("invalid bar")
	}
}

func TestC022LongZeroDecayExplicitUnknown(t *testing.T) {
	p, v := c022Fixture()
	p.Count = 1200
	p.Cutoff = int64(p.Count)*p.Step + p.DecisionLag
	v = v[:3]
	for i := 3; i < p.Count; i++ {
		end := int64(i+1) * p.Step
		v = append(v, C022Bar{p.Identity, end - p.Step, end, end, 19, 19, 19, 19, true})
	}
	q, e := C022Audit(p, v)
	if e != nil || q.NumericRangeUnknown == 0 {
		t.Fatal("subnormal decay falsely treated as ordinary zero", q.NumericRangeUnknown, e)
	}
}

func TestC022ReviewerOwnDecisionVisibility(t *testing.T) {
	p, v := c022Fixture()
	r, e := C022Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	late := v[2]
	late.AvailableAt = 32
	late.Identity.Scope = "WRONG"
	late.High = -1
	late.Start = -1
	q, e := C022Audit(p, append(append([]C022Bar(nil), v...), late))
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Error("late duplicate altered timely history", q, e)
	}
	prefix := append(append([]C022Bar(nil), v[:2]...), v[3:]...)
	q, e = C022Audit(p, append(prefix, late))
	if e != nil || q.Rows[2].Evidence != "LATE" || q.Rows[2].ADXKnown {
		t.Error("late invalid payload considered visible", q, e)
	}
	dup := v[2]
	if q, e = C022Audit(p, append(v, dup)); e == nil {
		t.Error("two timely duplicates accepted", q)
	}
}
func TestC022ReviewerADXDecayRange(t *testing.T) {
	s := c022State{prior: true, h: 10, l: 10, c: 10, movements: 2, dxCount: 2, tr: 100, pos: 10, neg: 10, adx: math.SmallestNonzeroFloat64}
	r := s.add(10, 10, 10, 2, 20)
	if r.ADXKnown || !r.DMIKnown || r.Evidence != "KNOWN_BAR_NUMERIC_RANGE_UNKNOWN" {
		t.Fatal(r)
	}
}
