package historical

import (
	"math"
	"reflect"
	"sort"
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

func TestT900x154HolmWhitespaceRegression(t *testing.T) {
	for _, id := range []string{"  ", "\t\n", "\u00a0"} {
		if out, err := T900x154HolmAdjust(map[string]float64{id: .01}, .05); err == nil || out.M != 0 || len(out.Adjusted) != 0 || len(out.Rejected) != 0 || len(out.Order) != 0 {
			t.Fatalf("whitespace ID accepted or partial output: %+v %v", out, err)
		}
	}
}
func TestT900x154HolmRawDuplicateRegression(t *testing.T) {
	// Legacy map construction would overwrite the first a and silently reduce
	// m to 2. Reject the original records before construction of any map.
	for _, raw := range [][]T900x154HolmRecord{
		{{"a", .01}, {"a", .9}, {"b", .04}},
		{{"a", .01}, {"a", .01}},
	} {
		before := append([]T900x154HolmRecord(nil), raw...)
		got, err := T900x154HolmAdjustRecords(raw, .05)
		if err == nil || got.M != 0 || len(got.Adjusted) != 0 || len(got.Rejected) != 0 || len(got.Order) != 0 || !reflect.DeepEqual(raw, before) {
			t.Fatalf("duplicate accepted or partial mutation: %+v %v", got, err)
		}
	}
}

// Unsorted independent reference: rank of a tied candidate is the number of
// strictly smaller p-values; later tied ranks cannot increase the maximum.
func t900x154HolmIndependentReference(records []T900x154HolmRecord, alpha float64) T900x154HolmResult {
	out := T900x154HolmResult{M: len(records), Alpha: alpha, Adjusted: map[string]float64{}, Rejected: map[string]bool{}}
	// This order is only for comparing output order; not used for adjustment.
	order := append([]T900x154HolmRecord(nil), records...)
	sort.Slice(order, func(i, j int) bool {
		return order[i].P < order[j].P || order[i].P == order[j].P && order[i].ID < order[j].ID
	})
	for _, r := range order {
		out.Order = append(out.Order, r.ID)
	}
	for _, r := range records {
		value := 0.
		for _, candidate := range records {
			if candidate.P > r.P {
				continue
			}
			smaller := 0
			for _, other := range records {
				if other.P < candidate.P {
					smaller++
				}
			}
			product := float64(len(records)-smaller) * candidate.P
			if product > value {
				value = product
			}
		}
		if value > 1 {
			value = 1
		}
		out.Adjusted[r.ID] = value
		out.Rejected[r.ID] = value <= alpha
	}
	return out
}
func TestT900x154HolmRecordsReferenceAndBoundary(t *testing.T) {
	families := [][]T900x154HolmRecord{
		{{"only", 0}}, {{"only", .05}}, {{"only", 1}},
		{{"c", .2}, {"a", .01}, {"b", .04}},
		{{"high", .8}, {"tie-b", .02}, {"first", .01}, {"one", 1}, {"tie-a", .02}, {"middle", .04}, {"zero", 0}},
	}
	for _, raw := range families {
		before := append([]T900x154HolmRecord(nil), raw...)
		for _, alpha := range []float64{.03, .05, .08, .14, math.SmallestNonzeroFloat64, math.Nextafter(1, 0)} {
			want := t900x154HolmIndependentReference(raw, alpha)
			got, err := T900x154HolmAdjustRecords(raw, alpha)
			if err != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(raw, before) {
				t.Fatalf("reference or mutation: got=%+v want=%+v err=%v", got, want, err)
			}
			pvalues := make(map[string]float64, len(raw))
			for _, r := range raw {
				pvalues[r.ID] = r.P
			}
			legacy, err := T900x154HolmAdjust(pvalues, alpha)
			if err != nil || !reflect.DeepEqual(got, legacy) {
				t.Fatal("map compatibility", legacy, err)
			}
			for _, r := range raw {
				if pvalues[r.ID] != r.P {
					t.Fatal("map mutation")
				}
			}
			reverse := append([]T900x154HolmRecord(nil), raw...)
			for i, j := 0, len(reverse)-1; i < j; i, j = i+1, j-1 {
				reverse[i], reverse[j] = reverse[j], reverse[i]
			}
			again, err := T900x154HolmAdjustRecords(reverse, alpha)
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Fatal("reorder mismatch", again, err)
			}
			for i := 1; i < len(got.Order); i++ {
				if got.Adjusted[got.Order[i]] < got.Adjusted[got.Order[i-1]] {
					t.Fatal("monotonicity")
				}
			}
		}
	}
}
func TestT900x154HolmInvalidBoundsBothAPIs(t *testing.T) {
	check := func(got T900x154HolmResult, err error) {
		t.Helper()
		if err == nil || got.M != 0 || len(got.Adjusted) != 0 || len(got.Rejected) != 0 || len(got.Order) != 0 {
			t.Fatalf("invalid family accepted or partial result: %+v %v", got, err)
		}
	}
	for _, alpha := range []float64{-1, 0, 1, 2, math.NaN(), math.Inf(1), math.Inf(-1)} {
		check(T900x154HolmAdjust(map[string]float64{"x": .1}, alpha))
		check(T900x154HolmAdjustRecords([]T900x154HolmRecord{{"x", .1}}, alpha))
	}
	for _, p := range []float64{-.1, math.Nextafter(1, 2), math.NaN(), math.Inf(1), math.Inf(-1)} {
		check(T900x154HolmAdjust(map[string]float64{"valid": .1, "bad": p}, .05))
		check(T900x154HolmAdjustRecords([]T900x154HolmRecord{{"valid", .1}, {"bad", p}}, .05))
	}
	check(T900x154HolmAdjustRecords(nil, .05))
	check(T900x154HolmAdjustRecords([]T900x154HolmRecord{{"valid", .1}, {" \t", .2}}, .05))
	check(T900x154HolmAdjustRecords(make([]T900x154HolmRecord, T900x154HolmMaxFamily+1), .05))
}
