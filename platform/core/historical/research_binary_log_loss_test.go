package historical

import (
	"math"
	"testing"
)

func T900x177approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestT900x177ComputeBinaryLogLoss(t *testing.T) {
	eps := 1e-9
	// 1. p=0.5 y=1
	res := T900x177ComputeBinaryLogLoss([]float64{0.5}, []int{1})
	if !T900x177approxEqual(res.Average, math.Log(2), eps) || res.N != 1 || res.InfCount != 0 {
		t.Fatalf("case1 wrong: %+v", res)
	}
	// 2. p=0.5 y=0
	res = T900x177ComputeBinaryLogLoss([]float64{0.5}, []int{0})
	if !T900x177approxEqual(res.Average, math.Log(2), eps) || res.N != 1 || res.InfCount != 0 {
		t.Fatalf("case2 wrong: %+v", res)
	}
	// 3. perfect endpoints
	res = T900x177ComputeBinaryLogLoss([]float64{1}, []int{1})
	if res.Average != 0 || res.N != 1 || res.InfCount != 0 {
		t.Fatalf("case3.1 wrong: %+v", res)
	}
	res = T900x177ComputeBinaryLogLoss([]float64{0}, []int{0})
	if res.Average != 0 || res.N != 1 || res.InfCount != 0 {
		t.Fatalf("case3.2 wrong: %+v", res)
	}
	// 4. impossible endpoints
	res = T900x177ComputeBinaryLogLoss([]float64{0}, []int{1})
	if !math.IsNaN(res.Average) || res.N != 0 || res.InfCount != 1 {
		t.Fatalf("case4.1 wrong: %+v", res)
	}
	res = T900x177ComputeBinaryLogLoss([]float64{1}, []int{0})
	if !math.IsNaN(res.Average) || res.N != 0 || res.InfCount != 1 {
		t.Fatalf("case4.2 wrong: %+v", res)
	}
	// 5. near endpoints
	nearP := 1e-10
	res = T900x177ComputeBinaryLogLoss([]float64{nearP}, []int{1})
	expected := -math.Log(nearP)
	if !T900x177approxEqual(res.Average, expected, eps) || res.N != 1 || res.InfCount != 0 {
		t.Fatalf("case5.1 wrong: %+v", res)
	}
	nearP2 := 1 - 1e-10
	res = T900x177ComputeBinaryLogLoss([]float64{nearP2}, []int{0})
	expected = -math.Log1p(-nearP2)
	if !T900x177approxEqual(res.Average, expected, eps) || res.N != 1 || res.InfCount != 0 {
		t.Fatalf("case5.2 wrong: %+v", res)
	}
	// 6. probability out of range
	res = T900x177ComputeBinaryLogLoss([]float64{1.2}, []int{1})
	if !math.IsNaN(res.Average) || res.N != 0 || res.InfCount != 1 {
		t.Fatalf("case6 wrong: %+v", res)
	}
	// 7. NaN probability
	res = T900x177ComputeBinaryLogLoss([]float64{math.NaN()}, []int{1})
	if !math.IsNaN(res.Average) || res.N != 0 || res.InfCount != 1 {
		t.Fatalf("case7 wrong: %+v", res)
	}
	// 8. invalid label
	res = T900x177ComputeBinaryLogLoss([]float64{0.5}, []int{2})
	if !math.IsNaN(res.Average) || res.N != 0 || res.InfCount != 1 {
		t.Fatalf("case8 wrong: %+v", res)
	}
	// 9. mixed
	res = T900x177ComputeBinaryLogLoss([]float64{0.5, 0, 1}, []int{1, 0, 0})
	// finite rows: 0.5=>ln2 , 0=>0 ; mean ln2
	if !T900x177approxEqual(res.Average, math.Log(2), eps) || res.N != 2 || res.InfCount != 1 {
		t.Fatalf("case9 wrong: %+v", res)
	}
	// ensure input slices unchanged
	preds := []float64{0.5, 0.8}
	labs := []int{1, 0}
	T900x177ComputeBinaryLogLoss(preds, labs)
	if preds[0] != 0.5 || labs[1] != 0 {
		t.Fatalf("input mutated")
	}
}
