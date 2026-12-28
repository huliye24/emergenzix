package historical

import (
	"math"
	"testing"
)

func TestT900x154HolmAdjustHandFamily(t *testing.T) {
	p := map[string]float64{"a": 0.01, "b": 0.04, "c": 0.2}
	before := map[string]float64{"a": 0.01, "b": 0.04, "c": 0.2}
	res, err := T900x154HolmAdjust(p, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if res.M != 3 || math.Abs(res.Adjusted["a"]-0.03) > 1e-12 || math.Abs(res.Adjusted["b"]-0.08) > 1e-12 || math.Abs(res.Adjusted["c"]-0.2) > 1e-12 {
		t.Fatalf("hand family wrong: %+v", res)
	}
	if !res.Rejected["a"] || res.Rejected["b"] || res.Rejected["c"] {
		t.Fatalf("reject flags wrong: %+v", res.Rejected)
	}
	for id := range before {
		if p[id] != before[id] {
			t.Fatal("input mutated")
		}
	}
}

func TestT900x154HolmAdjustOneTiesZerosAndBoundary(t *testing.T) {
	one, err := T900x154HolmAdjust(map[string]float64{"x": 0.2}, 0.2)
	if err != nil || one.Adjusted["x"] != 0.2 || !one.Rejected["x"] {
		t.Fatalf("single/boundary wrong: %+v err=%v", one, err)
	}
	ties, err := T900x154HolmAdjust(map[string]float64{"b": 0.01, "a": 0.01}, 0.05)
	if err != nil || ties.Adjusted["a"] != 0.02 || ties.Adjusted["b"] != 0.02 || ties.Order[0] != "a" {
		t.Fatalf("ties wrong: %+v err=%v", ties, err)
	}
	zeros, err := T900x154HolmAdjust(map[string]float64{"z": 0, "o": 1}, 0.05)
	if err != nil || !zeros.Rejected["z"] || zeros.Rejected["o"] || zeros.Adjusted["o"] != 1 || zeros.Adjusted["z"] != 0 {
		t.Fatalf("zeros/ones wrong: %+v err=%v", zeros, err)
	}
	clip, err := T900x154HolmAdjust(map[string]float64{"a": 0.9, "b": 0.9}, 0.05)
	if err != nil || clip.Adjusted["a"] != 1 || clip.Adjusted["b"] != 1 {
		t.Fatalf("clipping wrong: %+v err=%v", clip, err)
	}
}

func TestT900x154HolmAdjustOrderAndInvalid(t *testing.T) {
	a, _ := T900x154HolmAdjust(map[string]float64{"a": 0.03, "b": 0.01}, 0.05)
	b, _ := T900x154HolmAdjust(map[string]float64{"b": 0.01, "a": 0.03}, 0.05)
	if a.Adjusted["a"] != b.Adjusted["a"] || a.Adjusted["b"] != b.Adjusted["b"] {
		t.Fatal("map-order dependence")
	}
	if a.Adjusted["a"] < a.Adjusted["b"] {
		t.Fatal("adjusted p-values must be monotone in sorted order")
	}
	bad := []struct {
		p     map[string]float64
		alpha float64
	}{
		{nil, 0.05},
		{map[string]float64{"": 0.1}, 0.05},
		{map[string]float64{"a": math.NaN()}, 0.05},
		{map[string]float64{"a": 1.1}, 0.05},
		{map[string]float64{"a": 0.1}, 0},
		{map[string]float64{"a": 0.1}, 1},
	}
	for i, x := range bad {
		if _, err := T900x154HolmAdjust(x.p, x.alpha); err == nil {
			t.Fatalf("bad case %d should reject", i)
		}
	}
}
