package strategy

import (
	"math"
	"testing"
)

func killc08AlmostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKILLC08OrthogonalInteraction(t *testing.T) {
	trainCoeffs := []float64{1, 2}
	span := [][]float64{{1, 0}}
	interaction := []float64{0, 1}
	residual, err := KILLC08NonlinearResidual(trainCoeffs, interaction, span)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := math.Sqrt(1)
	if !killc08AlmostEqual(residual, expected, 1e-9) {
		t.Fatalf("orthogonal residual expected %v, got %v", expected, residual)
	}
}

func TestKILLC08RedundantInteraction(t *testing.T) {
	trainCoeffs := []float64{1}
	span := [][]float64{{1, 0}}
	interaction := []float64{1, 0}
	residual, err := KILLC08NonlinearResidual(trainCoeffs, interaction, span)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if residual > 1e-12 {
		t.Fatalf("expected zero residual for redundant basis, got %v", residual)
	}
}

func TestKILLC08DistributionShift(t *testing.T) {
	trainCoeffs := []float64{1}
	span := [][]float64{{1, 0}}
	// shift: interaction slightly different
	interaction := []float64{1.1, 0.1}
	residual, err := KILLC08NonlinearResidual(trainCoeffs, interaction, span)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if residual <= 1e-12 {
		t.Fatalf("expected non-zero residual for shift, got %v", residual)
	}
}

func TestKILLC08MismatchedDimension(t *testing.T) {
	trainCoeffs := []float64{1}
	span := [][]float64{{1, 0}}
	interaction := []float64{1}
	if _, err := KILLC08NonlinearResidual(trainCoeffs, interaction, span); err == nil {
		t.Fatalf("expected error for mismatched dimension")
	}
}

func TestKILLC08Overflow(t *testing.T) {
	trainCoeffs := []float64{1}
	span := [][]float64{{1}}
	interaction := []float64{1e308, 1e308}
	if _, err := KILLC08NonlinearResidual(trainCoeffs, interaction, span); err == nil {
		t.Fatalf("expected error or panic for overflow but got none")
	}
}

func TestKILLC08ImmutableInputs(t *testing.T) {
	trainCoeffs := []float64{1, 2}
	span := [][]float64{{1, 0}, {0, 1}}
	interaction := []float64{1, 1}
	origInteraction := append([]float64(nil), interaction...)
	origSpan := make([][]float64, len(span))
	for i, v := range span {
		origSpan[i] = append([]float64(nil), v...)
	}
	_, err := KILLC08NonlinearResidual(trainCoeffs, interaction, span)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !killc08EqualVectors(interaction, origInteraction) || !killc08EqualMatrix(span, origSpan) {
		t.Fatalf("input slices were mutated")
	}
}

func killc08EqualVectors(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func killc08EqualMatrix(a, b [][]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !killc08EqualVectors(a[i], b[i]) {
			return false
		}
	}
	return true
}
