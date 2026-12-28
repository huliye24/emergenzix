package strategy

import (
	"math"
	"testing"
)

func TestKILSN01ValidatePCABasic(t *testing.T) {
	A := [][]float64{{2, 0}, {0, 1}}
	ev := []float64{2, 1}
	vec := [][]float64{{1, 0}, {0, 1}}
	if err := KILSN01ValidatePCA(A, ev, vec); err != nil {
		t.Fatalf("valid PCA rejected: %v", err)
	}
}

func TestKILSN01ValidatePCAInvalidCases(t *testing.T) {
	A := [][]float64{{2, 0}, {0, 1}}
	if err := KILSN01ValidatePCA(A, []float64{2, 1}, [][]float64{{1, 0}, {0, 1}}); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		a    [][]float64
		ev   []float64
		vec  [][]float64
	}{
		{"asymmetric", [][]float64{{2, 1}, {0, 1}}, []float64{2, 1}, [][]float64{{1, 0}, {0, 1}}},
		{"non-unit", A, []float64{2, 1}, [][]float64{{2, 0}, {0, 1}}},
		{"negative-eigenvalue", A, []float64{-1, 4}, [][]float64{{1, 0}, {0, 1}}},
		{"bad-reconstruction", A, []float64{1, 2}, [][]float64{{1, 0}, {0, 1}}},
		{"nan", [][]float64{{math.NaN(), 0}, {0, 1}}, []float64{2, 1}, [][]float64{{1, 0}, {0, 1}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := KILSN01ValidatePCA(tc.a, tc.ev, tc.vec); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestKILSN01ValidatePCAImmutabilityAndSingleDimension(t *testing.T) {
	A := [][]float64{{3}}
	ev := []float64{3}
	vec := [][]float64{{1}}
	if err := KILSN01ValidatePCA(A, ev, vec); err != nil {
		t.Fatal(err)
	}
	if A[0][0] != 3 || ev[0] != 3 || vec[0][0] != 1 {
		t.Fatal("input mutated")
	}
	if err := KILSN01ValidatePCA(nil, nil, nil); err == nil {
		t.Fatal("empty matrix must reject")
	}
}
