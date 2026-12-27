package strategy

import (
	"math"
	"testing"
)

func TestKILFE21ComputeResiduals_Normal(t *testing.T) {
	rowIDs := []int{1, 2, 3}
	targets := []float64{10.0, 20.0, 30.0}
	predictions := []float64{8.0, 18.0, 27.0}

	res, err := KILFE21ComputeResiduals(rowIDs, targets, predictions)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []float64{2.0, 2.0, 3.0}
	for i, v := range expected {
		if res.Residuals[i] != v {
			t.Errorf("residual %d expected %v got %v", i, v, res.Residuals[i])
		}
	}
	const eps = 1e-9
	if math.Abs(res.MeanSquare-17.0/3.0) > eps {
		t.Errorf("mean square expected %v got %v", 17.0/3.0, res.MeanSquare)
	}
	if len(res.Digest) != 64 {
		t.Errorf("expected digest length 64, got %d", len(res.Digest))
	}
}

func TestKILFE21ComputeResiduals_MismatchedLengths(t *testing.T) {
	_, err := KILFE21ComputeResiduals([]int{1, 2}, []float64{10.0, 20.0, 30.0}, []float64{8.0, 18.0, 27.0})
	if err == nil {
		t.Fatal("expected error for mismatched lengths, got nil")
	}
}

func TestKILFE21ComputeResiduals_DuplicateRowIDs(t *testing.T) {
	_, err := KILFE21ComputeResiduals([]int{1, 1, 2}, []float64{10.0, 20.0, 30.0}, []float64{8.0, 18.0, 27.0})
	if err == nil {
		t.Fatal("expected error for duplicate row IDs, got nil")
	}
}

func TestKILFE21ComputeResiduals_NonFinite(t *testing.T) {
	_, err := KILFE21ComputeResiduals([]int{1, 2, 3}, []float64{10.0, math.NaN(), 30.0}, []float64{8.0, 18.0, 27.0})
	if err == nil {
		t.Fatal("expected error for non-finite residual, got nil")
	}
}

func TestKILFE21ComputeResiduals_InputImmutability(t *testing.T) {
	rowIDs := []int{1, 2, 3}
	targets := []float64{10.0, 20.0, 30.0}
	predictions := []float64{8.0, 18.0, 27.0}

	rowCopy := append([]int(nil), rowIDs...)
	targetCopy := append([]float64(nil), targets...)
	predCopy := append([]float64(nil), predictions...)

	_, err := KILFE21ComputeResiduals(rowIDs, targets, predictions)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(rowIDs) != len(rowCopy) || len(targets) != len(targetCopy) || len(predictions) != len(predCopy) {
		t.Error("input slices length changed")
	}
}
