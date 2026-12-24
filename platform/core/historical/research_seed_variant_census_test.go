package historical

import (
	"reflect"
	"testing"
)

func TestSeedVariantCensus(t *testing.T) {
	s := []string{"s", "t"}
	v := []string{"a", "b"}
	run := func(rows ...SeedVariantRow) SeedVariantReport {
		r, e := SeedVariantCensus("d", s, v, rows)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	a := SeedVariantRow{"d", "s", "a", "success", "1"}
	b := SeedVariantRow{"d", "s", "b", "success", "2"}
	c := SeedVariantRow{"d", "t", "a", "success", "3"}
	d := SeedVariantRow{"d", "t", "b", "success", "4"}
	r := run(a, b, c, d)
	if r.CompletePairs != 2 || r.Total.Success != 4 || !reflect.DeepEqual(r, run(c, b, d, a)) {
		t.Fatal(r)
	}
	c.Outcome = "failure"
	d.Evidence = ""
	r = run(a, c, d)
	if r.Total != (GridCount{4, 1, 1, 0, 1, 1}) || r.BySeed["s"].Missing != 1 || r.ByVariant["a"].Failure != 1 {
		t.Fatal(r)
	}
	d.Outcome = "no_observation"
	d.Evidence = "4"
	if run(d).Total.NoObservation != 1 {
		t.Fatal("absence")
	}
	for _, x := range []SeedVariantRow{a, {"other", "s", "b", "success", "1"}, {"d", "u", "a", "success", "1"}, {"d", "s", "a", "failure", "2"}} {
		if _, e := SeedVariantCensus("d", s, v, []SeedVariantRow{a, x}); e == nil {
			t.Fatal(x)
		}
	}
	for _, ids := range [][]string{nil, {"a", "a"}, make([]string, 50001)} {
		if _, e := SeedVariantCensus("d", ids, v, nil); e == nil {
			t.Fatal("grid")
		}
	}
}
