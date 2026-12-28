package strategy

import (
	"reflect"
	"testing"
)

func c183Fixture() (C183Plan, []C183Bar) {
	id := C183Identity{"SYNTHETIC_HOLDOUT", "fixture", "v1", "BTC", "venue", "source", "INTEGER_PRICE_TICKS"}
	p := C183Plan{Identity: id, FrozenAt: 9, FirstEnd: 20, Step: 10, Cutoff: 80, LevelTicks: 100, LevelAvailableAt: 8, ExpectedBars: 7, Horizon: 1}
	raw := [][4]int64{{105, 108, 95, 96}, {95, 110, 94, 107}, {108, 109, 97, 98}, {97, 110, 97, 109}, {108, 110, 95, 96}, {110, 112, 94, 95}, {94, 111, 93, 110}}
	rows := []C183Bar{}
	for i, b := range raw {
		end := int64(i+2) * 10
		rows = append(rows, C183Bar{id, end, end, true, b[0], b[1], b[2], b[3]})
	}
	return p, rows
}
func TestC183StrictBodyAndQuality(t *testing.T) {
	p, r := c183Fixture()
	before := append([]C183Bar(nil), r...)
	q, e := EvaluateC183(p, r)
	if e != nil || q.ActualVerified || q.Execution != "NO_EXECUTION" || q.KnownPairs != 6 || q.Rows[0].BodySignal != "UP" || q.Rows[0].StrictSignal != "UP" || q.Rows[0].ForwardLabel != "DOWN" || q.Rows[2].BodySignal != "UP" || q.Rows[2].StrictSignal != "NONE" || q.Rows[2].ForwardLabel != "DOWN" || q.Body.Signals <= q.Strict.Signals || q.Body.Signals != q.Body.Hit+q.Body.Miss+q.Body.Flat+q.Body.Unknown+q.Body.Pending || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	r[0], r[6] = r[6], r[0]
	again, e := EvaluateC183(p, r)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(again, e)
	}
}
func TestC183CausalSignalVsLabel(t *testing.T) {
	p, r := c183Fixture()
	p.Cutoff = 30
	a, e := EvaluateC183(p, r)
	want, e2 := EvaluateC183(p, r[:2])
	if e != nil || e2 != nil || !reflect.DeepEqual(a, want) || a.Rows[0].BodySignal != "UP" || a.Rows[0].ForwardLabel != "PENDING" || a.Body.Pending != 1 {
		t.Fatal(a, e, e2)
	}
	p, r = c183Fixture()
	r[1].AvailableAt = 81
	r[1].High = -1
	a, e = EvaluateC183(p, r)
	want, e2 = EvaluateC183(p, append(append([]C183Bar(nil), r[:1]...), r[2:]...))
	if e != nil || e2 != nil || !reflect.DeepEqual(a, want) || a.MissingBars != 1 || a.Rows[0].BodySignal != "UNKNOWN" {
		t.Fatal(a, e, e2)
	}
	p, r = c183Fixture()
	r[1].AvailableAt = 31
	r[1].High = -1
	a, e = EvaluateC183(p, r)
	if e != nil || a.LateBars != 1 || a.Rows[0].BodySignal != "UNKNOWN" {
		t.Fatal(a, e)
	}
}
func TestC183IndependentBodyReference(t *testing.T) {
	// Hand boundaries exhaust opposite bearish prior, bullish second.
	a := C183Bar{Open: 105, Close: 95, Low: 90, High: 110}
	for op := int64(94); op <= 96; op++ {
		for cl := int64(104); cl <= 106; cl++ {
			b := C183Bar{Open: op, Close: cl, Low: 89, High: 111}
			want := "NONE"
			if op <= 95 && cl >= 105 && (op < 95 || cl > 105) {
				want = "UP"
			}
			if got := c183Body(a, b); got != want {
				t.Fatal(op, cl, got)
			}
		}
	}
	p, r := c183Fixture()
	p.LevelTicks = 200
	q, e := EvaluateC183(p, r)
	if e != nil || q.Body.Signals != 0 || q.BodyGeometry == 0 {
		t.Fatal(q, e)
	}
}
func TestC183RejectMalformed(t *testing.T) {
	for _, mut := range []func(*C183Plan, []C183Bar){
		func(p *C183Plan, r []C183Bar) { p.LevelAvailableAt = p.FrozenAt + 1 },
		func(p *C183Plan, r []C183Bar) { r[0].Low = 0 },
		func(p *C183Plan, r []C183Bar) { r[0].Identity.Source = "wrong" },
		func(p *C183Plan, r []C183Bar) { r[0].AvailableAt = r[0].End - 1 },
		func(p *C183Plan, r []C183Bar) { r[1] = r[0] },
	} {
		p, r := c183Fixture()
		mut(&p, r)
		q, e := EvaluateC183(p, r)
		if e == nil || len(q.Rows) > 0 {
			t.Fatal(q, e)
		}
	}
}

func TestC183LateReceiptCannotPoisonTimely(t *testing.T) {
	p, r := c183Fixture()
	want, e := EvaluateC183(p, r)
	if e != nil {
		t.Fatal(e)
	}
	late := r[1]
	late.AvailableAt = late.End + 1
	late.High = -1
	q, e := EvaluateC183(p, append(append([]C183Bar(nil), r...), late))
	if e != nil || !reflect.DeepEqual(q, want) {
		t.Error("late duplicate poisoned timely")
	}
	late.Identity.Source = "foreign"
	q, e = EvaluateC183(p, append([]C183Bar{late}, r...))
	if e != nil || !reflect.DeepEqual(q, want) {
		t.Error("late foreign poisoned timely")
	}
}
