package strategy

import (
	"math"
	"testing"
)

func TestKILLC06DiagnoseMatrixIdentity(t *testing.T) {
	A := [][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	d := KILLC06DiagnoseMatrix(A, 0)
	if d.ConditionNumber != 1 {
		t.Fatalf("identity cond must be 1 got %v", d.ConditionNumber)
	}
	if d.Rank != 3 {
		t.Fatalf("identity rank 3 got %d", d.Rank)
	}
	if d.NearSingular {
		t.Fatalf("identity not near singular")
	}
}

func TestKILLC06DiagnoseMatrixDiagonal(t *testing.T) {
	A := [][]float64{{2, 0, 0}, {0, 3, 0}, {0, 0, 4}}
	d := KILLC06DiagnoseMatrix(A, 0)
	if d.ConditionNumber != 4/2.0 {
		t.Fatalf("cond expect 2 got %v", d.ConditionNumber)
	}
}

func TestKILLC06DiagnoseMatrixNearSingular(t *testing.T) {
	A := [][]float64{{1e-10, 0, 0}, {0, 2, 0}, {0, 0, 3}}
	d := KILLC06DiagnoseMatrix(A, 0)
	if !d.NearSingular {
		t.Fatalf("should be near singular")
	}
}

func TestKILLC06DiagnoseMatrixDuplicateFactors(t *testing.T) {
	A := [][]float64{{1, 1}, {1, 1}}
	d := KILLC06DiagnoseMatrix(A, 0)
	if d.Rank != 1 {
		t.Fatalf("duplicate rank 1 expected, got %d", d.Rank)
	}
	if !d.NearSingular {
		t.Fatalf("duplicate should be near singular")
	}
}

func TestKILLC06DiagnoseMatrixMalformed(t *testing.T) {
	A := [][]float64{{1, 2, 3}, {4, 5, 6}}
	d := KILLC06DiagnoseMatrix(A, 0)
	if !d.Invalid {
		t.Fatalf("malformed must be invalid")
	}
}

func TestKILLC06DiagnoseSolveOverflow(t *testing.T) {
	A := [][]float64{{1e200}}
	w := []float64{1e200}
	r := []float64{0}
	d := KILLC06DiagnoseSolve(A, w, r, 0)
	if !d.Overflow {
		t.Fatalf("overflow expected")
	}
}

func TestKILLC06DiagnoseSolveIdentity(t *testing.T) {
	A := [][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	w := []float64{1, 1, 1}
	r := []float64{2, 2, 2}
	d := KILLC06DiagnoseSolve(A, w, r, 0)
	if d.Overflow || d.Invalid {
		t.Fatalf("unexpected flags")
	}
	resNorm := math.Sqrt(3)
	if math.Abs(d.ResidualNorm-resNorm) > 1e-12 {
		t.Fatalf("residual norm expected %v got %v", resNorm, d.ResidualNorm)
	}
}
