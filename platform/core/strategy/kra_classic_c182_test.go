package strategy

import (
	"reflect"
	"testing"
)

func c182Fixture() (C182Plan, C182Frame) {
	id := C182Identity{"SYNTHETIC", "fixture", "1", "src", "ASSET", "venue", "INTEGER_PRICE_TICKS"}
	d := C182H4*2 + C182M30/2
	p := C182Plan{id, 1, d, []int64{d}}
	f := C182Frame{DecisionAt: d}
	for _, period := range []int64{C182H4, C182H1, C182M30} {
		end := d / period * period
		f.Bars = append(f.Bars, C182Bar{id, period, end - period, end, end, true, 100, 101})
	}
	return p, f
}
func TestC182All27IndependentSigns(t *testing.T) {
	for a := -1; a <= 1; a++ {
		for b := -1; b <= 1; b++ {
			for c := -1; c <= 1; c++ {
				p, f := c182Fixture()
				for i, v := range []int{a, b, c} {
					f.Bars[i].Close = 100 + int64(v)
				}
				before := append([]C182Bar(nil), f.Bars...)
				q, e := EvaluateC182(p, []C182Frame{f})
				want := "FLAT"
				if a+b+c == 3 {
					want = "LONG"
				} else if a+b+c == -3 {
					want = "SHORT"
				}
				if e != nil || q.Rows[0].Direction != want || q.Complete != 1 || q.ObservedBars != 3 || q.Long+q.Short+q.Flat != 1 || !reflect.DeepEqual(before, f.Bars) {
					t.Fatal(q, e)
				}
			}
		}
	}
}
func TestC182UnknownVsFlatAndClock(t *testing.T) {
	p, f := c182Fixture()
	f.Bars[1].AvailableAt = f.DecisionAt + 1
	f.Bars[1].Open = -1
	q, e := EvaluateC182(p, []C182Frame{f})
	if e != nil || q.Unknown != 1 || q.Flat != 0 || q.Rows[0].Periods[1].Reason != "LATE" {
		t.Fatal(q, e)
	}
	q, e = EvaluateC182(p, nil)
	if e != nil || q.Expected != 1 || q.Unknown != 1 || q.ObservedBars != 0 {
		t.Fatal(q, e)
	}
	for _, bad := range []func(*C182Frame){func(f *C182Frame) { f.Bars[0].AvailableAt = 0 }, func(f *C182Frame) { f.Bars[0].End += 1 }, func(f *C182Frame) { f.Bars[0].Identity.Instrument = "OTHER" }, func(f *C182Frame) { f.Bars[0].Close = 0 }, func(f *C182Frame) { f.Bars[1] = f.Bars[0] }} {
		p, f = c182Fixture()
		bad(&f)
		if q, e = EvaluateC182(p, []C182Frame{f}); e == nil {
			t.Fatal(q)
		}
	}
}
func TestC182ReceiptAndReorder(t *testing.T) {
	p, f := c182Fixture()
	g := f
	g.DecisionAt++
	g.Bars = append([]C182Bar(nil), f.Bars...)
	p.Decisions = append(p.Decisions, g.DecisionAt)
	p.Cutoff++
	r, e := EvaluateC182(p, []C182Frame{g, f})
	q, e2 := EvaluateC182(p, []C182Frame{f, g})
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e, e2)
	}
	g.Bars[0].Close++
	if r, e = EvaluateC182(p, []C182Frame{g, f}); e == nil {
		t.Fatal(r)
	}
}

func TestC182LateReceiptCannotBackdate(t *testing.T) {
	p, f := c182Fixture()
	g := f
	g.DecisionAt++
	g.Bars = append([]C182Bar(nil), f.Bars...)
	p.Decisions = append(p.Decisions, g.DecisionAt)
	p.Cutoff = g.DecisionAt
	f.Bars[0].AvailableAt = g.DecisionAt + 1
	f.Bars[0].Open = -1
	f.Bars[0].Close = -2
	// The later frame claims an earlier availability for the very same slot.
	g.Bars[0].AvailableAt = g.DecisionAt
	if q, e := EvaluateC182(p, []C182Frame{g, f}); e == nil {
		t.Fatal("retroactively available receipt accepted", q)
	}
	// Consistent arrival after first decision and at the second: hidden
	// placeholder values are never compared/read before actual arrival.
	f.Bars[0].AvailableAt = g.DecisionAt
	q, e := EvaluateC182(p, []C182Frame{g, f})
	if e != nil || q.Unknown != 1 || q.Long != 1 || q.Rows[0].Periods[0].Reason != "LATE" || q.Rows[1].Periods[0].Direction != "LONG" {
		t.Fatal(q, e)
	}
	// Both frames declare a late arrival; a different claimed timestamp
	// remains inconsistent even though neither price is yet observable.
	f.Bars[0].AvailableAt = g.DecisionAt + 2
	g.Bars[0].AvailableAt = g.DecisionAt + 3
	g.Bars[0].Open = -3
	if q, e = EvaluateC182(p, []C182Frame{f, g}); e == nil {
		t.Fatal("conflicting late receipt accepted", q)
	}
}
