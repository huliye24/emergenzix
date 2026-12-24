package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestH209_Identical(t *testing.T) {
	a := []float64{1, 2, 3}
	b := []float64{1, 2, 3}
	res, err := KSDistance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.D != 0 {
		t.Errorf("expected D=0, got %v", res.D)
	}
	if res.Coordinate != 1 {
		t.Errorf("expected earliest coordinate 1, got %v", res.Coordinate)
	}
}

func TestH209_Disjoint(t *testing.T) {
	a := []float64{0, 0}
	b := []float64{1, 1}
	res, err := KSDistance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.D != 1 {
		t.Errorf("unexpected distance, got %v", res.D)
	}
	if res.Coordinate != 0 {
		t.Errorf("expected earliest coordinate 0, got %v", res.Coordinate)
	}
}

func TestH209_UnequalHandExample(t *testing.T) {
	// a has more values on the left side
	a := []float64{1, 2, 2}
	b := []float64{2}
	res, err := KSDistance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expected D: at 1, Fa=0.333, Fb=0.0 => diff 0.333
	// at 2, Fa=1.0, Fb=1.0 => diff 0
	if math.Abs(res.D-0.3333333333333333) > 1e-9 {
		t.Errorf("expected D≈0.333, got %v", res.D)
	}
	if res.Coordinate != 1 {
		t.Errorf("expected coordinate 1, got %v", res.Coordinate)
	}
}

func TestH209_Ties(t *testing.T) {
	a := []float64{1, 1, 2}
	b := []float64{1, 2, 2}
	res, err := KSDistance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.D != 1.0/3 {
		t.Errorf("unexpected distance, got %v", res.D)
	}
	if res.Coordinate != 1 {
		t.Errorf("expected coordinate 1, got %v", res.Coordinate)
	}
}

func TestH209_Symmetry(t *testing.T) {
	a := []float64{0, 1, 3}
	b := []float64{2, 4}
	res1, err := KSDistance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	res2, err := KSDistance(b, a)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res1.SizeA != res2.SizeB || res1.SizeB != res2.SizeA || res1.Coordinate != res2.Coordinate || res1.D != res2.D {
		t.Errorf("results not symmetric: %+v vs %+v", res1, res2)
	}
}

func TestH209_MonotoneTransform(t *testing.T) {
	// transform f(x)=2x
	a := []float64{1, 2, 3}
	b := []float64{2, 4, 6}
	res1, err := KSDistance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	res2, err := KSDistance([]float64{0.5, 1, 1.5}, []float64{1, 2, 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(res1.D-res2.D) > 1e-9 {
		t.Errorf("expected same D after monotone transform, got %v vs %v", res1.D, res2.D)
	}
}

func TestH209_InvalidInput(t *testing.T) {
	_, err := KSDistance([]float64{1, math.NaN()}, []float64{2})
	if err == nil {
		t.Fatalf("expected error for NaN input")
	}
	_, err = KSDistance([]float64{}, []float64{1})
	if err == nil {
		t.Fatalf("expected error for empty slice")
	}
}

func TestH209_NoMutation(t *testing.T) {
	a := []float64{1, 2, 3}
	b := []float64{4, 5, 6}
	aCopy := append([]float64{}, a...)
	bCopy := append([]float64{}, b...)
	_, err := KSDistance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(a, aCopy) || !reflect.DeepEqual(b, bCopy) {
		t.Errorf("input slices were mutated")
	}
}

func TestKSRepeatedSupport(t *testing.T) {
	r, e := KSDistance([]float64{1, 1, 2}, []float64{2, 1, 1})
	if e != nil || r.D != 0 || r.Coordinate != 1 {
		t.Fatal(r, e)
	}
}
