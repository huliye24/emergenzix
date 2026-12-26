package historical

import "testing"

func TestME32(t *testing.T) {
	a := ME32Signal{"a", 1, true}
	b := ME32Signal{"b", -1, true}
	x := []ME32Pair{{1, 1, a, a}, {2, 2, a, b}, {3, 3, a, ME32Signal{}}, {4, 4, b, ME32Signal{"x", 0, true}}}
	r, e := ME32Compare("btc", "range", "a1", "b1", x, 4, 2, .5)
	if e != nil || !r.Candidate || r.Paired != 2 || r.SameSource != 1 || r.Flat != 1 || r.Unknown != 1 || r.Conflict != 1 || r.Agreement != .5 {
		t.Fatal(r, e)
	}
	if _, e = ME32Compare("btc", "range", "a1", "b1", x, 3, 2, .5); e == nil {
		t.Fatal("future")
	}
}
