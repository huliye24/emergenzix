package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"reflect"
	"testing"
)

func TestT900x365KRAClassicC051Trend(t *testing.T) {
	s := T900x365KRAClassicC051{}
	for _, v := range []domain.Bar{{Instrument: "TEST", Open: 100, Close: 110}, {Instrument: "TEST", Open: 110, Close: 100}, {Instrument: "TEST", Open: 100, Close: 100}} {
		if got := s.OnBar(Context{}, v); len(got) != 0 {
			t.Fatal(got)
		}
	}
}
func c051Fixture() (C051Plan, []C051Bar, []C051Bar) {
	id := C051Identity{"SYNTHETIC", "fixture", "1", "INTEGER_PRICE_TICKS"}
	a, b := C051Market{"A", "V", "srcA"}, C051Market{"B", "V", "srcB"}
	p := C051Plan{id, a, b, 0, 10, 10, 1, 31, 3, 500}
	x, y := []C051Bar{}, []C051Bar{}
	for i := 0; i < 3; i++ {
		end := int64(i+1) * 10
		x = append(x, C051Bar{id, a, end - 10, end, end, true, 100, 105})
		y = append(y, C051Bar{id, b, end - 10, end, end, true, 100, 105})
	}
	return p, x, y
}
func TestC051FixedPairThreshold(t *testing.T) {
	p, a, b := c051Fixture()
	a[1].Close = 95
	b[1].Close = 95
	b[2].Close = 104
	q, e := EvaluateC051(p, a, b)
	if e != nil || q.Up != 1 || q.Down != 1 || q.Unconfirmed != 1 || q.Unknown != 0 || q.Rows[2].ADirection != "UP" || q.Rows[2].Confirmation != "UNCONFIRMED" {
		t.Fatal(q, e)
	}
	// Compare integer threshold against independent exact fixture.
	for x := -6; x <= 6; x++ {
		for y := -6; y <= 6; y++ {
			p, a, b = c051Fixture()
			a[0].Close = 100 + int64(x)
			b[0].Close = 100 + int64(y)
			r, e := EvaluateC051(p, a, b)
			want := "UNCONFIRMED"
			if x >= 5 && y >= 5 {
				want = "CONFIRMED_UP"
			} else if x <= -5 && y <= -5 {
				want = "CONFIRMED_DOWN"
			}
			if e != nil || r.Rows[0].Confirmation != want {
				t.Fatal(x, y, r, e)
			}
		}
	}
}
func TestC051LateMissingWrongMarket(t *testing.T) {
	p, a, b := c051Fixture()
	b[0].AvailableAt = 12
	b[0].Open = -1
	q, e := EvaluateC051(p, a, b)
	if e != nil || q.Unknown != 1 || q.Rows[0].BReason != "LATE" {
		t.Fatal(q, e)
	}
	r, e := EvaluateC051(p, a, b[1:])
	if e != nil || r.Rows[0].BReason != "MISSING" || r.Unknown != 1 {
		t.Fatal(r, e)
	}
	p, a, b = c051Fixture()
	before := append([]C051Bar(nil), b...)
	q, e = EvaluateC051(p, a, b)
	r, e2 := EvaluateC051(p, a, b)
	if e != nil || e2 != nil || !reflect.DeepEqual(q, r) || !reflect.DeepEqual(before, b) {
		t.Fatal(r, e2)
	}
	for _, mut := range []func([]C051Bar){func(b []C051Bar) { b[0].Market = p.A }, func(b []C051Bar) { b[0].Identity.Version = "other" }, func(b []C051Bar) { b[0].End++ }, func(b []C051Bar) { b[0].AvailableAt = 9 }, func(b []C051Bar) { b[0].Close = 0 }, func(b []C051Bar) { b[1] = b[0] }} {
		b = append([]C051Bar(nil), before...)
		mut(b)
		if r, e = EvaluateC051(p, a, b); e == nil {
			t.Fatal(r)
		}
	}
}

func TestC051FreezeBeforeFirstInterval(t *testing.T) {
	p, a, b := c051Fixture()
	p.FirstEnd += 10
	p.Cutoff += 10
	for _, rows := range [][]C051Bar{a, b} {
		for i := range rows {
			rows[i].Start += 10
			rows[i].End += 10
			rows[i].AvailableAt += 10
		}
	}
	p.FrozenAt = p.FirstEnd - p.Step
	if q, e := EvaluateC051(p, a, b); e != nil || q.Complete != p.Count {
		t.Fatal("exact interval start should pass", q, e)
	}
	p.FrozenAt++
	if q, e := EvaluateC051(p, a, b); e == nil {
		t.Fatal("frozen after first interval opened", q)
	}
	p.FrozenAt = -1
	if q, e := EvaluateC051(p, a, b); e == nil {
		t.Fatal("negative freeze", q)
	}
}
