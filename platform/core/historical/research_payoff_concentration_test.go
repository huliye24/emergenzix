package historical

import (
	"math"
	"reflect"
	"testing"
)

func payoffApproxEqual(a, b, eps float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return math.Abs(a-b) <= eps
}

func TestH196_concentrationParts(t *testing.T) {
	tests := []struct {
		name     string
		contribs map[string]float64
		topK     int
		exp      ConcentrationResult
	}{
		{
			name:     "all equal positives",
			contribs: map[string]float64{"a": 1, "b": 1, "c": 1, "d": 1, "e": 1, "f": 1, "g": 1, "h": 1, "i": 1, "j": 1},
			topK:     3,
			exp: ConcentrationResult{
				TotalPos:     10,
				TotalNegAbs:  0,
				PosCount:     10,
				NegCount:     0,
				TopKPosSum:   3,
				TopKPosCount: 3,
				TopKNegSum:   0,
				TopKNegCount: 0,
				TopKPosShare: 0.3,
				TopKNegShare: math.NaN(),
				PosHHI:       0.1,
				NegHHI:       math.NaN(),
			},
		},
		{
			name:     "one dominant",
			contribs: map[string]float64{"a": 10, "b": 1, "c": 1, "d": 1, "e": 1, "f": 1, "g": 1, "h": 1, "i": 1, "j": 1},
			topK:     3,
			exp: ConcentrationResult{
				TotalPos:     19,
				TotalNegAbs:  0,
				PosCount:     10,
				NegCount:     0,
				TopKPosSum:   12,
				TopKPosCount: 3,
				TopKNegSum:   0,
				TopKNegCount: 0,
				TopKPosShare: 12 / 19.0,
				TopKNegShare: math.NaN(),
				PosHHI:       109.0 / 361.0,
				NegHHI:       math.NaN(),
			},
		},
		{
			name:     "all zeros",
			contribs: map[string]float64{"a": 0, "b": 0, "c": 0},
			topK:     2,
			exp: ConcentrationResult{
				TotalPos:     0,
				TotalNegAbs:  0,
				PosCount:     0,
				NegCount:     0,
				TopKPosSum:   0,
				TopKPosCount: 0,
				TopKNegSum:   0,
				TopKNegCount: 0,
				TopKPosShare: math.NaN(),
				TopKNegShare: math.NaN(),
				PosHHI:       math.NaN(),
				NegHHI:       math.NaN(),
			},
		},
		{
			name:     "all loss",
			contribs: map[string]float64{"a": -1, "b": -2, "c": -3},
			topK:     1,
			exp: ConcentrationResult{
				TotalPos:     0,
				TotalNegAbs:  6,
				PosCount:     0,
				NegCount:     3,
				TopKPosSum:   0,
				TopKPosCount: 0,
				TopKNegSum:   3,
				TopKNegCount: 1,
				TopKPosShare: math.NaN(),
				TopKNegShare: 3 / 6.0,
				PosHHI:       math.NaN(),
				NegHHI:       7.0 / 18.0,
			},
		},
		{
			name:     "mixed",
			contribs: map[string]float64{"a": 5, "b": -4, "c": 3, "d": -2, "e": 1},
			topK:     2,
			exp: ConcentrationResult{
				TotalPos:     9,
				TotalNegAbs:  6,
				PosCount:     3,
				NegCount:     2,
				TopKPosSum:   8,
				TopKPosCount: 2,
				TopKNegSum:   6,
				TopKNegCount: 2,
				TopKPosShare: 8 / 9.0,
				TopKNegShare: 6 / 6.0,
				PosHHI:       35.0 / 81.0,
				NegHHI:       5.0 / 9.0,
			},
		},
		{
			name:     "topk ties",
			contribs: map[string]float64{"a": 5, "b": 5, "c": 4, "d": 3},
			topK:     2,
			exp: ConcentrationResult{
				TotalPos:     17,
				TotalNegAbs:  0,
				PosCount:     4,
				NegCount:     0,
				TopKPosSum:   10,
				TopKPosCount: 2,
				TopKNegSum:   0,
				TopKNegCount: 0,
				TopKPosShare: 10 / 17.0,
				TopKNegShare: math.NaN(),
				PosHHI:       75.0 / 289.0,
				NegHHI:       math.NaN(),
			},
		},
		{
			name:     "topk > len",
			contribs: map[string]float64{"a": 4, "b": 3},
			topK:     5,
			exp: ConcentrationResult{
				TotalPos:     7,
				TotalNegAbs:  0,
				PosCount:     2,
				NegCount:     0,
				TopKPosSum:   7,
				TopKPosCount: 2,
				TopKNegSum:   0,
				TopKNegCount: 0,
				TopKPosShare: 1.0,
				TopKNegShare: math.NaN(),
				PosHHI:       25.0 / 49.0,
				NegHHI:       math.NaN(),
			},
		},
		{
			name:     "invalid values",
			contribs: map[string]float64{"a": 1, "b": math.NaN(), "c": -2, "d": math.Inf(1)},
			topK:     2,
			exp: ConcentrationResult{
				TotalPos:     1,
				TotalNegAbs:  2,
				PosCount:     1,
				NegCount:     1,
				TopKPosSum:   1,
				TopKPosCount: 1,
				TopKNegSum:   2,
				TopKNegCount: 1,
				TopKPosShare: 1 / 1.0,
				TopKNegShare: 2 / 2.0,
				PosHHI:       1.0,
				NegHHI:       1.0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := concentrationParts(tt.contribs, tt.topK)
			if !payoffApproxEqual(got.TotalPos, tt.exp.TotalPos, 1e-9) {
				t.Fatalf("TotalPos: got %v exp %v", got.TotalPos, tt.exp.TotalPos)
			}
			if !payoffApproxEqual(got.TotalNegAbs, tt.exp.TotalNegAbs, 1e-9) {
				t.Fatalf("TotalNegAbs: got %v exp %v", got.TotalNegAbs, tt.exp.TotalNegAbs)
			}
			if got.PosCount != tt.exp.PosCount || got.NegCount != tt.exp.NegCount {
				t.Fatalf("Counts mismatch: got (%d,%d) exp (%d,%d)", got.PosCount, got.NegCount, tt.exp.PosCount, tt.exp.NegCount)
			}
			if !payoffApproxEqual(got.TopKPosSum, tt.exp.TopKPosSum, 1e-9) {
				t.Fatalf("TopKPosSum: got %v exp %v", got.TopKPosSum, tt.exp.TopKPosSum)
			}
			if !payoffApproxEqual(got.TopKNegSum, tt.exp.TopKNegSum, 1e-9) {
				t.Fatalf("TopKNegSum: got %v exp %v", got.TopKNegSum, tt.exp.TopKNegSum)
			}
			if got.TopKPosCount != tt.exp.TopKPosCount || got.TopKNegCount != tt.exp.TopKNegCount {
				t.Fatalf("TopK counts mismatch: got (%d,%d) exp (%d,%d)", got.TopKPosCount, got.TopKNegCount, tt.exp.TopKPosCount, tt.exp.TopKNegCount)
			}
			if !payoffApproxEqual(got.TopKPosShare, tt.exp.TopKPosShare, 1e-9) {
				t.Fatalf("TopKPosShare: got %v exp %v", got.TopKPosShare, tt.exp.TopKPosShare)
			}
			if !payoffApproxEqual(got.TopKNegShare, tt.exp.TopKNegShare, 1e-9) {
				t.Fatalf("TopKNegShare: got %v exp %v", got.TopKNegShare, tt.exp.TopKNegShare)
			}
			if !payoffApproxEqual(got.PosHHI, tt.exp.PosHHI, 1e-9) {
				t.Fatalf("PosHHI: got %v exp %v", got.PosHHI, tt.exp.PosHHI)
			}
			if !payoffApproxEqual(got.NegHHI, tt.exp.NegHHI, 1e-9) {
				t.Fatalf("NegHHI: got %v exp %v", got.NegHHI, tt.exp.NegHHI)
			}
		})
	}
}

func TestH196_ComputeConcentrationPermutation(t *testing.T) {
	m1 := make(map[string]float64)
	m1["x"] = 3
	m1["y"] = 5
	m1["z"] = 1
	res1 := concentrationParts(m1, 2)
	m2 := map[string]float64{"y": 5, "x": 3, "z": 1}
	res2 := concentrationParts(m2, 2)
	if !math.IsNaN(res1.NegHHI) || !math.IsNaN(res2.NegHHI) || !math.IsNaN(res1.TopKNegShare) || !math.IsNaN(res2.TopKNegShare) {
		t.Fatal("undefined denominator")
	}
	res1.NegHHI, res2.NegHHI, res1.TopKNegShare, res2.TopKNegShare = 0, 0, 0, 0
	if !reflect.DeepEqual(res1, res2) {
		t.Fatalf("Results differ on permutation: %v vs %v", res1, res2)
	}
}

func TestH196_NoMutation(t *testing.T) {
	orig := map[string]float64{"a": 2, "b": -3, "c": 4}
	copyOrig := make(map[string]float64)
	for k, v := range orig {
		copyOrig[k] = v
	}
	concentrationParts(orig, 2)
	if !reflect.DeepEqual(orig, copyOrig) {
		t.Fatalf("Input map mutated: %v vs %v", orig, copyOrig)
	}
}

func TestPayoffContract(t *testing.T) {
	rows := []PayoffContribution{{"a", 0}, {"b", -2}, {"c", -1}}
	r, e := PayoffConcentration("usd", rows, 3)
	if e != nil || r.Rows != 3 || r.TopKNegCount != 2 || r.TopKNegShare != 1 || !math.IsNaN(r.PosHHI) {
		t.Fatal(r, e)
	}
	for _, k := range []int{0, 4} {
		if _, e = PayoffConcentration("usd", rows, k); e == nil {
			t.Fatal(k)
		}
	}
	for _, x := range []PayoffContribution{{"a", 1}, {"d", math.NaN()}, {"", 1}} {
		if _, e = PayoffConcentration("usd", append(rows, x), 1); e == nil {
			t.Fatal(x)
		}
	}
}
