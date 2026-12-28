package historical

import (
	"math"
	"reflect"
	"testing"
)

func t900x178FloatClose(a, b, eps float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	if math.IsInf(a, 0) && math.IsInf(b, 0) {
		return true
	}
	return math.Abs(a-b) <= eps
}

func TestT900x178ZeroMatrix(t *testing.T) {
	zero := [][]int{{0, 0}, {0, 0}}
	_, err := ComputeTransitionEntropy(zero)
	if err == nil {
		t.Errorf("expected error for zero total, got nil")
	}
}

func TestT900x178UniformRow(t *testing.T) {
	uniform := [][]int{{1, 1, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}}
	res, err := ComputeTransitionEntropy(uniform)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedRowEntropy := math.Log2(4.0)
	if !t900x178FloatClose(res.RowEntropies[0], expectedRowEntropy, 1e-12) {
		t.Errorf("row entropy %v, expected %v", res.RowEntropies[0], expectedRowEntropy)
	}
	if !t900x178FloatClose(res.TotalEntropy, expectedRowEntropy, 1e-12) {
		t.Errorf("total entropy %v, expected %v", res.TotalEntropy, expectedRowEntropy)
	}
}

func TestT900x178MixedRows(t *testing.T) {
	mixed := [][]int{{1, 1, 0}, {1, 1, 1}, {0, 0, 0}}
	res, err := ComputeTransitionEntropy(mixed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r0Ent := 1.0 // entropy of uniform 2
	r1Ent := math.Log2(3.0)
	weighted := (2.0/5.0)*r0Ent + (3.0/5.0)*r1Ent
	if !t900x178FloatClose(res.RowEntropies[0], r0Ent, 1e-12) {
		t.Errorf("row0 %v expected %v", res.RowEntropies[0], r0Ent)
	}
	if !t900x178FloatClose(res.RowEntropies[1], r1Ent, 1e-12) {
		t.Errorf("row1 %v expected %v", res.RowEntropies[1], r1Ent)
	}
	if !t900x178FloatClose(res.TotalEntropy, weighted, 1e-12) {
		t.Errorf("total %v expected %v", res.TotalEntropy, weighted)
	}
}

func TestT900x178ZeroRow(t *testing.T) {
	data := [][]int{{1, 2}, {0, 0}}
	res, err := ComputeTransitionEntropy(data)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !math.IsNaN(res.RowEntropies[1]) {
		t.Errorf("expected NaN for zero row")
	}
	ent0 := -(1.0/3*math.Log2(1.0/3) + 2.0/3*math.Log2(2.0/3))
	if !t900x178FloatClose(res.TotalEntropy, ent0, 1e-12) {
		t.Errorf("total %v expected %v", res.TotalEntropy, ent0)
	}
}

func TestT900x178Bounds(t *testing.T) {
	uniform256 := make([][]int, 256)
	for r := range uniform256 {
		uniform256[r] = make([]int, 256)
		for i := range uniform256[r] {
			uniform256[r][i] = 1
		}
	}
	res, err := ComputeTransitionEntropy(uniform256)
	if err != nil {
		t.Fatalf("err %v", err)
	}
	if res.TotalEntropy > 8+1e-12 {
		t.Errorf("entropy out of bounds: %v", res.TotalEntropy)
	}
}

func TestT900x178RaggedMatrixRejected(t *testing.T) {
	if _, err := ComputeTransitionEntropy([][]int{{1, 2}, {3}}); err == nil {
		t.Fatal("ragged transition matrix was accepted")
	}
	if _, err := ComputeTransitionEntropy([][]int{{1, 2, 3}}); err == nil {
		t.Fatal("non-square transition matrix was accepted")
	}
}

func TestT900x178OverflowTotalsRejected(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	if _, err := ComputeTransitionEntropy([][]int{{maxInt, 0}, {1, 0}}); err == nil {
		t.Fatal("transition count total overflow was not rejected")
	}
}

func TestT900x178NegativeValues(t *testing.T) {
	neg := [][]int{{-1, 2}, {0, 0}}
	if _, err := ComputeTransitionEntropy(neg); err == nil {
		t.Errorf("expected error for negative count")
	}
}

func TestT900x178Permutation(t *testing.T) {
	a := [][]int{{1, 2}, {4, 5}}
	b := [][]int{{4, 5}, {1, 2}}
	ra, _ := ComputeTransitionEntropy(a)
	rb, _ := ComputeTransitionEntropy(b)
	if !t900x178FloatClose(ra.TotalEntropy, rb.TotalEntropy, 1e-12) {
		t.Errorf("permutation changed entropy")
	}
}

func TestT900x178TotalAndDefined(t *testing.T) {
	r, e := ComputeTransitionEntropy([][]int{{1, 2}, {0, 0}})
	if e != nil || r.Total != 3 || len(r.RowDefined) != 2 || !r.RowDefined[0] || r.RowDefined[1] {
		t.Fatal("missing denominator or explicit undefined mask", r, e)
	}
}
func TestT900x178ExtremeMinority(t *testing.T) {
	m := int(^uint(0) >> 1)
	r, e := ComputeTransitionEntropy([][]int{{m - 1, 1}, {0, 0}})
	p := 1 / float64(m)
	want := -(1-p)*math.Log1p(-p)/math.Ln2 - p*math.Log2(p)
	if e != nil || math.Abs(r.TotalEntropy-want) > want*1e-14 {
		t.Fatal("lost majority term", r, e, want)
	}
}

func TestT900x178PermutationAndImmutable(t *testing.T) {
	a := [][]int{{1, 4, 5}, {0, 0, 0}, {11, 3, 7}}
	before := make([][]int, len(a))
	for i := range a {
		before[i] = append([]int(nil), a[i]...)
	}
	perm := []int{2, 0, 1}
	b := make([][]int, 3)
	for i := range b {
		b[i] = make([]int, 3)
		for j := range b[i] {
			b[i][j] = a[perm[i]][perm[j]]
		}
	}
	x, e := ComputeTransitionEntropy(a)
	if e != nil {
		t.Fatal(e)
	}
	y, e := ComputeTransitionEntropy(b)
	if e != nil || x.Total != 31 || x.Vocabulary != 3 || x.TotalEntropy != y.TotalEntropy || !reflect.DeepEqual(a, before) {
		t.Fatal(x, y, e)
	}
	for i, j := range perm {
		if x.RowDefined[j] != y.RowDefined[i] || x.RowTotals[j] != y.RowTotals[i] || !t900x178FloatClose(x.RowEntropies[j], y.RowEntropies[i], 0) {
			t.Fatal(i, j, x, y)
		}
	}
}
func TestT900x178DeterministicAndSingle(t *testing.T) {
	for _, a := range [][][]int{{{9}}, {{0, 4}, {7, 0}}} {
		r, e := ComputeTransitionEntropy(a)
		if e != nil || r.TotalEntropy != 0 {
			t.Fatal(r, e)
		}
		for i := range a {
			if !r.RowDefined[i] || r.RowEntropies[i] != 0 {
				t.Fatal(r)
			}
		}
	}
	if _, e := ComputeTransitionEntropy(make([][]int, 257)); e == nil {
		t.Fatal("vocab cap")
	}
}
