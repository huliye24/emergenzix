package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestC053LegacyCausalPrefixAndValidate(t *testing.T) {
	for _, tc := range []struct {
		prices []float64
		want   []int
	}{
		{[]float64{5, 5, 5}, []int{1, 1, 1}},
		{[]float64{1, 2, 3, 4, 5}, []int{1, 1, 1, 1, 1}},
		{[]float64{1, 2, 3, 2, 1, 2, 3}, []int{1, 1, 1, 2, 2, 3, 3}},
		{[]float64{1, 2, 1, 2, 1, 2, 1}, []int{1, 1, 2, 3, 4, 5, 6}},
		{[]float64{1, 2, 1, .5}, []int{1, 1, 2, 2}},
	} {
		for i := 1; i <= len(tc.prices); i++ {
			if got := T900x367DetectWaves(tc.prices[:i]); !reflect.DeepEqual(got, tc.want[:i]) {
				t.Fatal(got, tc.want[:i])
			}
		}
	}
	for _, w := range [][]int{nil, {2, 1, -1}, {1, 3}, {1, 2, 1}, {0}} {
		if _, err := T900x367ValidateWaves(w); err == nil {
			t.Fatal(w)
		}
	}
	if n, e := T900x367ValidateWaves([]int{1, 1, 2, 3, 3, 4}); e != nil || n != 4 {
		t.Fatal(n, e)
	}
	for _, p := range [][]float64{{1, math.NaN(), 2}, {1, math.Inf(1)}, {0, 1}, {-1}} {
		if v := T900x367DetectWaves(p); v != nil {
			t.Fatal(v)
		}
	}
}
func c053Fixture() (C053Plan, []C053Point) {
	id := C053Identity{"SYNTHETIC", "fixture", "v1", "BTC", "venue", "source", "INTEGER_PRICE_TICKS"}
	vals := []int64{100, 102, 106, 103, 100, 104, 107}
	p := C053Plan{id, 0, 10, 10, 1, 71, len(vals), 2, 5}
	rows := []C053Point{}
	for i, v := range vals {
		end := int64(i+1) * 10
		rows = append(rows, C053Point{id, end, end, true, v})
	}
	return p, rows
}
func TestC053FrozenTwoHypotheses(t *testing.T) {
	p, r := c053Fixture()
	before := append([]C053Point(nil), r...)
	q, e := EvaluateC053(p, r)
	if e != nil || q.ActualVerified || q.Observed != 7 || q.Unconfirmed != 1 || q.Agreed != 3 || q.Ambiguous != 3 || q.PathUnknown != 0 || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	f, s := []int{0, 1, 1, 2, 2, 3, 3}, []int{0, 0, 1, 1, 2, 2, 3}
	for i, row := range q.Rows {
		if row.Fast.Wave != f[i] || row.Slow.Wave != s[i] {
			t.Fatal(i, row)
		}
		pp := p
		pp.Expected = i + 1
		pp.Cutoff = row.DecisionAt
		prefix, e := EvaluateC053(pp, r[:i+1])
		if e != nil || !reflect.DeepEqual(prefix.Rows, q.Rows[:i+1]) {
			t.Fatal(i, prefix, e)
		}
	}
	r[0], r[6] = r[6], r[0]
	q2, e := EvaluateC053(p, r)
	if e != nil || !reflect.DeepEqual(q, q2) {
		t.Fatal(q2, e)
	}
}
func TestC053GapLateNoRestart(t *testing.T) {
	p, r := c053Fixture()
	r[1].AvailableAt = r[1].End + 2
	r[1].PriceTicks = -1
	q, e := EvaluateC053(p, r)
	if e != nil || q.Late != 1 || q.Observed != 6 || q.PathUnknown != 6 || q.Rows[1].Status != "UNKNOWN_LATE" || q.Rows[6].Status != "UNKNOWN_PATH_AFTER_GAP" || q.Rows[6].Fast.Wave != 0 {
		t.Fatal(q, e)
	}
	p, r = c053Fixture()
	q, e = EvaluateC053(p, r[1:])
	if e != nil || q.Missing != 1 || q.PathUnknown != 7 || q.Agreed != 0 {
		t.Fatal(q, e)
	}
}
func TestC053RejectIdentityTimeBounds(t *testing.T) {
	for _, mut := range []func(*C053Plan, []C053Point){
		func(p *C053Plan, r []C053Point) { p.FrozenAt = 1 },
		func(p *C053Plan, r []C053Point) { p.SlowTicks = p.FastTicks },
		func(p *C053Plan, r []C053Point) { r[0].Identity.PriceUnit = "USD" },
		func(p *C053Plan, r []C053Point) { r[0].AvailableAt = 9 },
		func(p *C053Plan, r []C053Point) { r[0].PriceTicks = 0 },
		func(p *C053Plan, r []C053Point) { r[0].Known = false },
		func(p *C053Plan, r []C053Point) { r[1] = r[0] },
		func(p *C053Plan, r []C053Point) { p.Expected = C053MaxRows + 1 },
		func(p *C053Plan, r []C053Point) { p.FirstEnd = math.MaxInt64 - 7; p.Step = 2 },
	} {
		p, r := c053Fixture()
		mut(&p, r)
		q, e := EvaluateC053(p, r)
		if e == nil || len(q.Rows) > 0 {
			t.Fatal(q, e)
		}
	}
}
func TestC053IndependentFirstReversalCases(t *testing.T) {
	// Reference computes initial direction and the first reversal using
	// extrema of three explicit samples, not detector implementation.
	for a := int64(95); a <= 105; a++ {
		for b := int64(95); b <= 105; b++ {
			p, r := c053Fixture()
			p.Expected = 3
			p.Cutoff = 31
			r = r[:3]
			r[1].PriceTicks = a
			r[2].PriceTicks = b
			q, e := EvaluateC053(p, r)
			if e != nil {
				t.Fatal(e)
			}
			for _, h := range []C053Hypothesis{q.Rows[2].Fast, q.Rows[2].Slow} {
				wave, dir := 0, "UNKNOWN"
				d := h.Threshold
				if a >= 100+d {
					wave, dir = 1, "UP"
					if b <= a-d {
						wave, dir = 2, "DOWN"
					}
				} else if a <= 100-d {
					wave, dir = 1, "DOWN"
					if b >= a+d {
						wave, dir = 2, "UP"
					}
				} else if b >= 100+d {
					wave, dir = 1, "UP"
				} else if b <= 100-d {
					wave, dir = 1, "DOWN"
				}
				if h.Wave != wave || h.Direction != dir {
					t.Fatal(a, b, h, wave, dir)
				}
			}
		}
	}
}

func TestC053NoFutureReceiptAtCutoff(t *testing.T) {
	p, r := c053Fixture()
	r[1].AvailableAt = p.Cutoff + 1
	omitted := append(append([]C053Point(nil), r[:1]...), r[2:]...)
	want, e := EvaluateC053(p, omitted)
	if e != nil {
		t.Fatal(e)
	}
	for _, price := range []int64{102, -1, C053MaxPrice + 1} {
		r[1].PriceTicks = price
		got, e := EvaluateC053(p, r)
		if e != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("future receipt changed report: %+v vs %+v, %v", got, want, e)
		}
	}
	if want.Missing != 1 || want.Late != 0 || want.Rows[1].Status != "UNKNOWN_MISSING" {
		t.Fatal(want)
	}
	r[1].AvailableAt = p.Cutoff
	got, e := EvaluateC053(p, r)
	if e != nil || got.Late != 1 || got.Missing != 0 || got.Rows[1].Status != "UNKNOWN_LATE" {
		t.Fatal(got, e)
	}
	// Earlier path, when later physical input is also present, must equal
	// an explicitly truncated historical input; actual visible late remains late.
	p, r = c053Fixture()
	whole, e := EvaluateC053(p, r)
	if e != nil {
		t.Fatal(e)
	}
	p.Expected = 3
	p.Cutoff = 31
	prefix, e := EvaluateC053(p, r[:3])
	if e != nil {
		t.Fatal(e)
	}
	all, e := EvaluateC053(p, r)
	if e != nil || !reflect.DeepEqual(prefix, all) || !reflect.DeepEqual(prefix.Rows, whole.Rows[:3]) {
		t.Fatal(all, e)
	}
}
