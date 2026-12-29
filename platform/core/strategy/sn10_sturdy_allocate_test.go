package strategy

import (
	"reflect"
	"testing"
)

func TestSN10RedMultiSegment(t *testing.T) {
	a, c, _, e := AllocateSturdyBudget([]Pool{{ID: "A", MaxCapacity: 10, Segments: []Segment{{3, 20}, {4, 10}}}}, 9, 1)
	if e != nil || a["A"] != 7 || c != 2 {
		t.Fatalf("allocation %v cash %v error %v", a, c, e)
	}
}
func TestSN10AllocationOrderAndReserve(t *testing.T) {
	p := []Pool{
		{ID: "A", MinCapacity: 10, MaxCapacity: 30, Segments: []Segment{{10, 200}, {10, 100}}},
		{ID: "B", MinCapacity: 5, MaxCapacity: 20, Segments: []Segment{{5, 300}, {5, 50}}},
	}
	a, c, why, e := AllocateSturdyBudget(p, 70, 5)
	if e != nil || a["A"] != 30 || a["B"] != 15 || c != 25 {
		t.Fatalf("allocation %v cash %d error %v", a, c, e)
	}
	q := []Pool{p[1], p[0]}
	b, d, w2, e := AllocateSturdyBudget(q, 70, 5)
	if e != nil || !reflect.DeepEqual(a, b) || c != d || !reflect.DeepEqual(why, w2) {
		t.Fatal("input order changes result")
	}
	a, c, _, e = AllocateSturdyBudget(p, 35, 5)
	if e != nil || a["A"] != 20 || a["B"] != 10 || c != 5 {
		t.Fatalf("scarce budget %v %d %v", a, c, e)
	}
	if p[0].Segments[0].MarginalBP != 200 || p[1].ID != "B" {
		t.Fatal("mutated input")
	}
}
func TestSN10AllocationBoundsAndTie(t *testing.T) {
	p := []Pool{{ID: "B", MaxCapacity: 10, Segments: []Segment{{8, 10}}}, {ID: "A", MaxCapacity: 5, Segments: []Segment{{3, 10}, {3, 10}}}}
	a, c, _, e := AllocateSturdyBudget(p, 7, 1)
	if e != nil || a["A"] != 5 || a["B"] != 1 || c != 1 {
		t.Fatalf("tie or clipping %v %d %v", a, c, e)
	}
	a, c, _, e = AllocateSturdyBudget([]Pool{{ID: "N", MinCapacity: 7, MaxCapacity: 20, Segments: []Segment{{5, -5}, {10, -10}}}}, 25, 3)
	if e != nil || a["N"] != 7 || c != 18 {
		t.Fatal("negative benefit should remain cash")
	}
	max := int(^uint(0) >> 1)
	a, c, _, e = AllocateSturdyBudget([]Pool{{ID: "A", MinCapacity: max - 2, MaxCapacity: max, Segments: []Segment{{2, 1}}}}, max, 1)
	if e != nil || a["A"] != max-1 || c != 1 {
		t.Fatal("max budget")
	}
}
func TestSN10AllocationReject(t *testing.T) {
	max := int(^uint(0) >> 1)
	for _, tc := range []struct {
		p    []Pool
		b, c int
	}{
		{nil, 5, 0},
		{[]Pool{{ID: "A", MaxCapacity: 10}}, -1, 0},
		{[]Pool{{ID: "A", MaxCapacity: 10}}, 1, 2},
		{[]Pool{{ID: "A", MaxCapacity: 10}}, 1, -1},
		{[]Pool{{ID: "A", MinCapacity: -1, MaxCapacity: 10}}, 5, 0},
		{[]Pool{{ID: "A", MinCapacity: 3, MaxCapacity: 2}}, 5, 0},
		{[]Pool{{ID: "A", MinCapacity: 3, MaxCapacity: 4}, {ID: "B", MinCapacity: 3, MaxCapacity: 4}}, 5, 0},
		{[]Pool{{ID: "A", MaxCapacity: 10}, {ID: "A", MaxCapacity: 10}}, 5, 0},
		{[]Pool{{ID: "A", MaxCapacity: 10, Segments: []Segment{{-1, 5}}}}, 5, 0},
		{[]Pool{{ID: "A", MaxCapacity: 10, Segments: []Segment{{1, -10}, {1, -5}}}}, 5, 0},
		{[]Pool{{ID: "A", MaxCapacity: max, Segments: []Segment{{max, 10}, {1, 5}}}}, max, 0},
	} {
		a, c, r, e := AllocateSturdyBudget(tc.p, tc.b, tc.c)
		if e == nil || a != nil || c != 0 || r != nil {
			t.Fatalf("invalid accepted %#v %d %v %v", a, c, r, e)
		}
	}
}
