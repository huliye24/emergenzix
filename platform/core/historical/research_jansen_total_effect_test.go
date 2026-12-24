package historical

import (
	"math"
	"strconv"
	"testing"
)

func TestH205_TotalEffectZeroDiff(t *testing.T) {
	inp := map[string]FactorData{
		"factor1": {A: []float64{1, 2}, B: []float64{3, 4}, ABi: []float64{1, 2}},
	}
	est, err := fixtureJansen(inp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := est["factor1"]
	if got != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
}

func TestH205_TotalEffectNonZero(t *testing.T) {
	inp := map[string]FactorData{
		"factor1": {A: []float64{1, 2, 3}, B: []float64{4, 5, 6}, ABi: []float64{7, 8, 9}},
	}
	est, err := fixtureJansen(inp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := est["factor1"]
	// compute expected manually
	// V calculation
	vals := []float64{1, 2, 3, 4, 5, 6}
	mean := 0.0
	for _, v := range vals {
		mean += v
	}
	mean /= float64(len(vals))
	varSum := 0.0
	for _, v := range vals {
		varSum += (v - mean) * (v - mean)
	}
	V := varSum / float64(len(vals))
	// estimate
	diffSq := 0.0
	for i := 0; i < 3; i++ {
		diff := inp["factor1"].A[i] - inp["factor1"].ABi[i]
		diffSq += diff * diff
	}
	exp := diffSq / 3.0 / (2 * V)
	if math.Abs(got-exp) > 1e-12 {
		t.Fatalf("expected %v, got %v", exp, got)
	}
}

func TestH205_MultipleFactorsZeroDiff(t *testing.T) {
	inp := map[string]FactorData{
		"f1": {A: []float64{5, 6, 7}, B: []float64{8, 9, 10}, ABi: []float64{5, 6, 7}},
		"f2": {A: []float64{2, 3}, B: []float64{4, 5}, ABi: []float64{2, 3}},
	}
	est, err := fixtureJansen(inp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if est["f1"] != 0 || est["f2"] != 0 {
		t.Fatalf("expected zero for both factors, got %v %v", est["f1"], est["f2"])
	}
}

func TestH205_LengthMismatch(t *testing.T) {
	inp := map[string]FactorData{
		"f1": {A: []float64{1, 2, 3}, B: []float64{4, 5}, ABi: []float64{1, 2, 3}},
	}
	_, err := fixtureJansen(inp)
	if err == nil {
		t.Fatalf("expected error due to length mismatch")
	}
}

func TestH205_NonFinite(t *testing.T) {
	inp := map[string]FactorData{
		"f1": {A: []float64{1, math.NaN()}, B: []float64{2, 3}, ABi: []float64{1, 2}},
	}
	_, err := fixtureJansen(inp)
	if err == nil {
		t.Fatalf("expected error due to non-finite value")
	}
}

func fixtureJansen(inp map[string]FactorData) (map[string]float64, error) {
	out := map[string]float64{}
	for id, x := range inp {
		ids := make([]string, len(x.A))
		for i := range ids {
			ids[i] = strconv.Itoa(i)
		}
		arm := func(v []float64) JansenArm { return JansenArm{"test", ids, v} }
		r, e := JansenEffects(arm(x.A), arm(x.B), map[string]JansenArm{id: arm(x.ABi)}, true)
		if e != nil {
			return nil, e
		}
		out[id] = r.Effects[id]
	}
	return out, nil
}
func TestJansenContract(t *testing.T) {
	a := JansenArm{"d", []string{"a", "b"}, []float64{0, 0}}
	b := JansenArm{"d", a.IDs, []float64{1, 1}}
	h := map[string]JansenArm{"x": b, "y": a}
	r, e := JansenEffects(a, b, h, true)
	if e != nil || r.Effects["x"] != 2 || r.Effects["y"] != 0 || a.Values[0] != 0 {
		t.Fatal(r, e)
	}
	if r, e := JansenEffects(a, a, h, true); e != nil || r.Defined {
		t.Fatal(r, e)
	}
	if _, e := JansenEffects(a, b, h, false); e == nil {
		t.Fatal("qualification")
	}
	for _, x := range []JansenArm{{"bad", a.IDs, a.Values}, {"d", []string{"b", "a"}, a.Values}, {"d", a.IDs, []float64{1, math.MaxFloat64}}} {
		h["x"] = x
		if _, e := JansenEffects(a, b, h, true); e == nil {
			t.Fatal(x)
		}
	}
}

func TestJansenAdditive(t *testing.T) {
	ids := []string{"0", "1", "2", "3"}
	a := JansenArm{"additive", ids, []float64{0, 1, 1, 2}}
	b := JansenArm{"additive", ids, []float64{2, 1, 1, 0}}
	h := JansenArm{"additive", ids, []float64{1, 2, 0, 1}}
	r, e := JansenEffects(a, b, map[string]JansenArm{"x": h}, true)
	if e != nil || math.Abs(r.Variance-.5) > 1e-12 || math.Abs(r.Effects["x"]-1) > 1e-12 || h.Values[0] != 1 {
		t.Fatal(r, e)
	}
}
