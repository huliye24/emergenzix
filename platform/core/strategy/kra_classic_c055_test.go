package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x368RenkoBuildBricks_Simple(t *testing.T) {
	prices := []float64{100, 115, 125, 110, 95, 85, 70}
	r := T900x368NewRenko(10)
	bricks := r.BuildBricks(prices)
	expected := []float64{110, 120, 110, 100, 90, 80, 70}
	if len(bricks) != len(expected) {
		t.Fatalf("expected %d bricks, got %d", len(expected), len(bricks))
	}
	for i, v := range expected {
		if bricks[i] != v {
			t.Fatalf("brick %d: expected %v, got %v", i, v, bricks[i])
		}
	}
}

func TestT900x368RenkoBuildBricks_MultiJump(t *testing.T) {
	prices := []float64{100, 150}
	r := T900x368NewRenko(10)
	bricks := r.BuildBricks(prices)
	expected := []float64{110, 120, 130, 140, 150}
	if len(bricks) != len(expected) {
		t.Fatalf("expected %d bricks, got %d", len(expected), len(bricks))
	}
	for i, v := range expected {
		if bricks[i] != v {
			t.Fatalf("brick %d: expected %v, got %v", i, v, bricks[i])
		}
	}
}

func TestC055InvalidOrdinalNoPartial(t *testing.T) {
	r := T900x368NewRenko(10)
	for _, x := range [][]float64{{100, 110, -1}, {100, 110, math.NaN()}, {100, 110, math.Inf(1)}, {100, 1e12}} {
		if got := r.BuildBricks(x); len(got) != 0 {
			t.Fatal("invalid or overbudget price yielded bricks", got)
		}
	}
}
func c055Fixture() (C055Plan, []C055Tick) {
	id := C055Identity{"SYNTHETIC", "fixture", "1", "A", "V", "src", "INTEGER_PRICE_TICKS"}
	p := C055Plan{Identity: id, FrozenAt: 2, Cutoff: 100, BrickTicks: 10, AnchorEventAt: 1, AnchorAvailableAt: 2, AnchorPrice: 100, ExpectedEvents: []int64{10, 20, 30, 40}, MaxBricks: 100}
	x := []C055Tick{}
	for i, price := range []int64{150, 155, 129, 90} {
		at := p.ExpectedEvents[i]
		x = append(x, C055Tick{id, at, at, true, price})
	}
	return p, x
}
func TestC055GroupedNoInventedFills(t *testing.T) {
	p, x := c055Fixture()
	q, e := ReplayC055(p, x)
	if e != nil || q.Expected != 4 || q.Observed != 4 || q.Groups != 3 || q.Bricks != 11 || q.UpBricks != 5 || q.DownBricks != 6 || q.Rows[0].Count != 5 || q.Rows[0].EventAt != 10 || q.Rows[0].AnchorBefore != 100 || q.Rows[0].AnchorAfter != 150 || q.Rows[1].Count != 0 || q.Rows[2].AnchorAfter != 130 || q.Rows[3].AnchorAfter != 90 {
		t.Fatal(q, e)
	}
	before := append([]C055Tick(nil), x...)
	again, e := ReplayC055(p, x)
	if e != nil || !reflect.DeepEqual(q, again) || !reflect.DeepEqual(before, x) {
		t.Fatal(again, e)
	}
	// Independent bounded repeated subtraction reference for integer ticks.
	for v := int64(1); v <= 200; v++ {
		p, x = c055Fixture()
		x[0].Price = v
		p.ExpectedEvents = p.ExpectedEvents[:1]
		x = x[:1]
		want := int64(100)
		count := 0
		for v-want >= 10 {
			want += 10
			count++
		}
		for want-v >= 10 {
			want -= 10
			count++
		}
		r, e := ReplayC055(p, x)
		if e != nil || r.Rows[0].AnchorAfter != want || r.Bricks != count {
			t.Fatal(v, r, e)
		}
	}
}
func TestC055MissingOrderAndBudget(t *testing.T) {
	p, x := c055Fixture()
	q, e := ReplayC055(p, []C055Tick{x[0], x[2], x[3]})
	if e != nil || q.Missing != 1 || q.PathUnknown != 3 || q.Bricks != 5 || q.PathKnownAtCutoff || q.Rows[2].Status != "UNKNOWN_PATH_AFTER_GAP" {
		t.Fatal(q, e)
	}
	p, x = c055Fixture()
	x[3].AvailableAt = 101
	x[3].Price = -1
	q, e = ReplayC055(p, x)
	if e != nil || q.Missing != 1 || q.Rows[3].Status != "UNKNOWN_LATE" {
		t.Fatal(q, e)
	}
	for _, mut := range []func(*C055Plan, []C055Tick){func(p *C055Plan, x []C055Tick) { x[1], x[2] = x[2], x[1] }, func(p *C055Plan, x []C055Tick) { x[0].Identity.Source = "other" }, func(p *C055Plan, x []C055Tick) { x[0].AvailableAt = 9 }, func(p *C055Plan, x []C055Tick) { x[0].Price = C055MaxPrice }, func(p *C055Plan, x []C055Tick) { p.MaxBricks = 4 }, func(p *C055Plan, x []C055Tick) { p.AnchorAvailableAt = 3 }} {
		p, x = c055Fixture()
		mut(&p, x)
		if q, e = ReplayC055(p, x); e == nil {
			t.Fatal(q)
		}
	}
}
