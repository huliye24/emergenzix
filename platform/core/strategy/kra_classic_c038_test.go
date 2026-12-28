package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestC038ExactFace(t *testing.T) {
	a := [][]float64{{1, 0}, {0, 1}}
	w, e := T900x351MinVariance(a, nil, []float64{.2, 1})
	if e != nil || w[0] != .2 || w[1] != .8 {
		t.Fatal(w, e)
	}
}
func TestC038Invalid(t *testing.T) {
	for _, a := range [][][]float64{{{1, 2}, {2, 1}}, {{1, 1}, {1, 1}}, {{1, 0}, {0, 1e-14}}, {{1, 0}, {.1, 1}}, {{1, math.NaN()}, {0, 1}}} {
		if w, e := T900x351MinVariance(a, nil, nil); e == nil {
			t.Fatal(a, w)
		}
	}
	if w, e := T900x351MinVariance([][]float64{{1, 0}, {0, 1}}, nil, []float64{.4, .4}); e == nil {
		t.Fatal(w)
	}
}
func TestC038FrozenStudy(t *testing.T) {
	p := C038Plan{Scope: "SYNTHETIC_OFFLINE", DatasetVersion: "v1", Source: "sim", Venue: "sim", Unit: "NONLEVERAGED_DECIMAL_RETURN", Assets: []string{"A", "B"}, FrozenAt: 5, TrainStart: 1, Step: 1, EvalStart: 5, Cutoff: 9, TrainCount: 4, EvalCount: 4, RiskParityWeights: []float64{2. / 3, 1. / 3}}
	rows := func(start int64, data [][]float64) []C038Row {
		r := []C038Row{}
		for i, x := range data {
			s := start + int64(i)
			r = append(r, C038Row{p.DatasetVersion, p.Source, p.Venue, p.Unit, s, s + 1, s + 1, true, p.Assets, x})
		}
		return r
	}
	a := rows(1, [][]float64{{.25, 0}, {-.25, 0}, {0, .5}, {0, -.5}})
	b := rows(5, [][]float64{{.5, 0}, {-.5, 0}, {0, .25}, {0, -.25}})
	r, e := C038FrozenStudy(p, a, b)
	if e != nil || !r.Defined || r.Weights[0] != .8 || r.Weights[1] != .2 || r.TrainVariance >= r.TrainRiskParityVariance || r.EvalVolatility <= r.EvalRiskParityVolatility {
		t.Fatal(r, e)
	}
	first := append([]float64(nil), r.Weights...)
	b[0].Returns = []float64{.75, 0}
	r, e = C038FrozenStudy(p, a, b)
	if e != nil || !reflect.DeepEqual(r.Weights, first) {
		t.Fatal(r, e)
	}
	b[0].AvailableAt = 10
	b[0].Returns = []float64{math.NaN()}
	r, e = C038FrozenStudy(p, a, b)
	if e != nil || r.Defined || r.ObservedEval != 3 {
		t.Fatal(r, e)
	}
	p.RiskParityWeights = []float64{.5, .5}
	b[0].AvailableAt = 6
	b[0].Returns = []float64{.5, 0}
	if r, e = C038FrozenStudy(p, a, b); e == nil {
		t.Fatal(r)
	}
}
func TestT900x351MinVarianceIdentity(t *testing.T) {
	cov := [][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	w, err := T900x351MinVariance(cov, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(w) != 3 {
		t.Fatalf("expected 3 weights, got %d", len(w))
	}
	for _, val := range w {
		if math.Abs(val-1.0/3.0) > 1e-9 {
			t.Errorf("weight %v not equal to 1/3", val)
		}
	}
}

func TestT900x351MinVarianceBounded(t *testing.T) {
	cov := [][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	lower := []float64{0.2, 0.2, 0.2}
	upper := []float64{1, 1, 1}
	w, err := T900x351MinVariance(cov, lower, upper)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(w) != 3 {
		t.Fatalf("expected 3 weights, got %d", len(w))
	}
	for i, val := range w {
		if val < lower[i]-1e-9 || val > upper[i]+1e-9 {
			t.Errorf("weight %d (%f) out of bounds", i, val)
		}
	}
	// sum should be 1
	sum := 0.0
	for _, val := range w {
		sum += val
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("weights sum to %f, expected 1", sum)
	}
}

func TestT900x351MinVarianceSingular(t *testing.T) {
	cov := [][]float64{{1, 1}, {1, 1}}
	_, err := T900x351MinVariance(cov, nil, nil)
	if err == nil {
		t.Fatalf("expected error for singular matrix, got nil")
	}
}

func TestC038GridReferenceAndImmutability(t *testing.T) {
	a := [][]float64{{2, .25}, {.25, 1}}
	before := [][]float64{{2, .25}, {.25, 1}}
	w, e := T900x351MinVariance(a, []float64{.4, 0}, nil)
	if e != nil || w[0] != .4 || w[1] != .6 || !reflect.DeepEqual(a, before) {
		t.Fatal(w, e)
	}
	// Exhaustive independent scalar grid verifies bounded optimizer.
	f := func(x float64) float64 { return 2*x*x + .5*x*(1-x) + (1-x)*(1-x) }
	for j := 400; j <= 1000; j++ {
		if f(float64(j)/1000) < f(w[0])-1e-14 {
			t.Fatal(j, w)
		}
	}
}
