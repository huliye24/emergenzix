package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestHolmAdjustedFamily(t *testing.T) {
	a := []HolmHypothesis{{"c", .2}, {"a", .01}, {"b", .04}}
	r, m, e := HolmAdjust(a, .08)
	if e != nil || m != 3 || a[0].ID != "c" || r["a"].Adjusted != .03 || r["b"] != (HolmDecision{.08, true}) || r["c"].Reject {
		t.Fatal(r, e)
	}
	for _, x := range []HolmHypothesis{{"", .5}, {"a", 0}, {"q", math.NaN()}, {"q", -1}} {
		if _, _, e = HolmAdjust(append(a, x), .05); e == nil {
			t.Fatal(x)
		}
	}
	r, _, e = HolmAdjust([]HolmHypothesis{{"b", .4}, {"a", .4}, {"z", 1}}, .5)
	if e != nil || r["a"] != r["b"] || r["a"].Adjusted != 1 {
		t.Fatal(r, e)
	}
}

// holmReference computes the definition independently for each hypothesis,
// without sorting or a running maximum. The first rank of a tied raw p-value
// is given by the number of strictly smaller p-values. Later tied ranks
// cannot increase the product, so this suffices for the family maximum.
func holmReference(family []HolmHypothesis, alpha float64) map[string]HolmDecision {
	result := make(map[string]HolmDecision, len(family))
	for _, h := range family {
		adjusted := 0.0
		for _, candidate := range family {
			if candidate.P > h.P {
				continue
			}
			smaller := 0
			for _, other := range family {
				if other.P < candidate.P {
					smaller++
				}
			}
			value := float64(len(family)-smaller) * candidate.P
			if value > adjusted {
				adjusted = value
			}
		}
		if adjusted > 1 {
			adjusted = 1
		}
		result[h.ID] = HolmDecision{Adjusted: adjusted, Reject: adjusted <= alpha}
	}
	return result
}

func TestHolmSingleAndBoundaryValues(t *testing.T) {
	for _, raw := range []float64{0, .05, 1} {
		family := []HolmHypothesis{{ID: "only", P: raw}}
		got, m, err := HolmAdjust(family, .05)
		want := HolmDecision{Adjusted: raw, Reject: raw <= .05}
		if err != nil || m != 1 || got["only"] != want {
			t.Fatalf("single raw=%g: got %v m=%d err=%v want=%v", raw, got, m, err, want)
		}
	}
	family := []HolmHypothesis{{"zero-a", 0}, {"zero-b", 0}, {"small", .025}, {"middle", .04}, {"one", 1}}
	got, m, err := HolmAdjust(family, .075)
	if err != nil || m != 5 || !reflect.DeepEqual(got, holmReference(family, .075)) ||
		got["zero-a"] != (HolmDecision{0, true}) || got["zero-b"] != got["zero-a"] ||
		got["one"] != (HolmDecision{1, false}) {
		t.Fatalf("zeros/one got %v m=%d err=%v", got, m, err)
	}
}

func TestHolmIndependentReferenceMonotonicAndPermutation(t *testing.T) {
	// Deliberately unordered, ties and large values force step-down
	// monotonicity and clipping; the input snapshot tests every field.
	family := []HolmHypothesis{{"e", .8}, {"b", .02}, {"a", .01}, {"f", 1}, {"c", .02}, {"d", .04}, {"z", 0}}
	before := append([]HolmHypothesis(nil), family...)
	alpha := .14
	want := holmReference(family, alpha)
	got, m, err := HolmAdjust(family, alpha)
	if err != nil || m != len(family) || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(family, before) {
		t.Fatalf("family mismatch, input mutation or invalid m: got %v want %v m=%d err=%v", got, want, m, err)
	}
	// Pairwise monotonicity check needs no sorted input.
	for _, a := range family {
		for _, b := range family {
			if a.P <= b.P && got[a.ID].Adjusted > got[b.ID].Adjusted {
				t.Fatalf("adjusted values not monotone: %v %v", a, b)
			}
		}
	}
	if got["b"] != got["c"] || got["e"].Adjusted != 1 || got["f"].Adjusted != 1 {
		t.Fatalf("ties or clipping lost: %v", got)
	}
	permuted := append([]HolmHypothesis(nil), family...)
	for i, j := 0, len(permuted)-1; i < j; i, j = i+1, j-1 {
		permuted[i], permuted[j] = permuted[j], permuted[i]
	}
	permutedBefore := append([]HolmHypothesis(nil), permuted...)
	again, n, err := HolmAdjust(permuted, alpha)
	if err != nil || n != m || !reflect.DeepEqual(again, got) || !reflect.DeepEqual(permuted, permutedBefore) {
		t.Fatalf("reorder or input mutation: got %v want %v n=%d err=%v", again, got, n, err)
	}
}

func TestHolmRejectInvalidCompleteFamilies(t *testing.T) {
	family := []HolmHypothesis{{"valid", .5}}
	for _, alpha := range []float64{-1, 0, 1, 2, math.NaN(), math.Inf(1), math.Inf(-1)} {
		r, m, err := HolmAdjust(family, alpha)
		if err == nil || r != nil || m != 0 {
			t.Fatalf("invalid alpha=%g returned family=%v, m=%d, err=%v", alpha, r, m, err)
		}
	}
	for _, p := range []float64{-.1, math.Nextafter(1, 2), math.NaN(), math.Inf(1), math.Inf(-1)} {
		r, m, err := HolmAdjust([]HolmHypothesis{{"valid", .5}, {"bad", p}}, .05)
		if err == nil || r != nil || m != 0 {
			t.Fatalf("invalid p=%g returned partial family=%v, m=%d, err=%v", p, r, m, err)
		}
	}
	for _, invalid := range [][]HolmHypothesis{
		nil,
		{{" ", .2}},
		{{"same", .1}, {"same", .2}},
		make([]HolmHypothesis, 100001),
	} {
		r, m, err := HolmAdjust(invalid, .05)
		if err == nil || r != nil || m != 0 {
			t.Fatalf("invalid family length=%d got m=%d err=%v", len(invalid), m, err)
		}
	}
}
