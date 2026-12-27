package strategy

import (
	"math"
	"testing"
)

func TestKILEV02PearsonICValid(t *testing.T) {
	f := []float64{1, 2, 3, 4, 5}
	r := []float64{2, 4, 6, 8, 10}
	eval := &Kilev02Evaluation{Factor: f, Return: r}
	ic, err := eval.PearsonIC()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ic == nil {
		t.Fatalf("expected IC, got nil")
	}
	if math.Abs(*ic-1.0) > 1e-12 {
		t.Fatalf("expected IC 1.0, got %v", *ic)
	}
}

func TestKILEV02PearsonUnequalLength(t *testing.T) {
	f := []float64{1, 2, 3}
	r := []float64{4, 5}
	eval := &Kilev02Evaluation{Factor: f, Return: r}
	if _, err := eval.PearsonIC(); err == nil {
		t.Fatalf("expected error for unequal lengths")
	}
}

func TestKILEV02SpearmanICWithTies(t *testing.T) {
	f := []float64{1, 1, 2, 3}
	r := []float64{4, 4, 5, 6}
	eval := &Kilev02Evaluation{Factor: f, Return: r}
	ic, err := eval.SpearmanIC()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ic == nil {
		t.Fatalf("expected IC, got nil")
	}
	if math.Abs(*ic-1.0) > 1e-12 {
		t.Fatalf("expected IC 1.0, got %v", *ic)
	}
}

func TestKILEV02ZeroVariance(t *testing.T) {
	f := []float64{3, 3, 3, 3}
	r := []float64{1, 2, 3, 4}
	eval := &Kilev02Evaluation{Factor: f, Return: r}
	ic, err := eval.PearsonIC()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ic != nil {
		t.Fatalf("expected nil IC for zero variance, got %v", *ic)
	}
}

func TestKILEV02InvalidSeries(t *testing.T) {
	eval := &Kilev02Evaluation{}
	if err := eval.Validate(); err == nil {
		t.Fatalf("expected error for empty series")
	}
}
