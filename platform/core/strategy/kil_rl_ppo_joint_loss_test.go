package strategy

import (
	"math"
	"testing"
)

func kilrl24AlmostEqual(a, b float64) bool {
	const eps = 1e-9
	return math.Abs(a-b) < eps
}

func TestKILRL24JointLossSimple(t *testing.T) {
	entries := []KILRL24JointLossEntry{{
		Surrogate: 0.8,
		ValueLoss: 0.1,
		Entropy:   0.05,
		CV:        1.0,
		CE:        0.01,
		Mask:      true,
	}}
	loss, err := KILRL24JointLoss(entries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := -0.8 + 1.0*0.1 - 0.01*0.05
	if !kilrl24AlmostEqual(loss, expected) {
		t.Fatalf("loss %v != expected %v", loss, expected)
	}
}

func TestKILRL24JointLossWithZeroCoeffs(t *testing.T) {
	entries := []KILRL24JointLossEntry{{
		Surrogate: 0.5,
		ValueLoss: 0.2,
		Entropy:   0.1,
		CV:        0.0,
		CE:        0.0,
		Mask:      true,
	}}
	loss, err := KILRL24JointLoss(entries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := -0.5
	if !kilrl24AlmostEqual(loss, expected) {
		t.Fatalf("expected %v got %v", expected, loss)
	}
}

func TestKILRL24JointLossMask(t *testing.T) {
	entries := []KILRL24JointLossEntry{
		{Surrogate: 0.3, ValueLoss: 0.1, Entropy: 0.02, CV: 1.0, CE: 0.1, Mask: false},
		{Surrogate: 0.7, ValueLoss: 0.2, Entropy: 0.05, CV: 1.0, CE: 0.1, Mask: true},
	}
	loss, err := KILRL24JointLoss(entries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// only second entry considered
	expected := -0.7 + 1.0*0.2 - 0.1*0.05
	if !kilrl24AlmostEqual(loss, expected) {
		t.Fatalf("expected %v got %v", expected, loss)
	}
}

func TestKILRL24JointLossInequality(t *testing.T) {
	entries := []KILRL24JointLossEntry{
		{Surrogate: 0.1, ValueLoss: 0.2, Entropy: 0.3, CV: 2.0, CE: 0.5, Mask: true},
		{Surrogate: 0.2, ValueLoss: 0.1, Entropy: 0.4, CV: 1.0, CE: 0.2, Mask: true},
	}
	loss, err := KILRL24JointLoss(entries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := -0.1 + 2.0*0.2 - 0.5*0.3
	expected += -0.2 + 1.0*0.1 - 0.2*0.4
	if !kilrl24AlmostEqual(loss, expected) {
		t.Fatalf("expected %v got %v", expected, loss)
	}
}

func TestKILRL24JointLossInvalidValues(t *testing.T) {
	entries := []KILRL24JointLossEntry{{Surrogate: math.NaN(), ValueLoss: 0.1, Entropy: 0.05, CV: 1, CE: 0, Mask: true}}
	_, err := KILRL24JointLoss(entries)
	if err == nil {
		t.Fatalf("expected error for NaN surrogate")
	}
}

func TestKILRL24JointLossOverflow(t *testing.T) {
	large := math.MaxFloat64 / 2
	entries := []KILRL24JointLossEntry{{Surrogate: large, ValueLoss: large, Entropy: large, CV: 2, CE: 2, Mask: true}}
	_, err := KILRL24JointLoss(entries)
	if err == nil {
		t.Fatalf("expected overflow error")
	}
}

func TestKILRL24JointLossFromSlices(t *testing.T) {
	sur := []float64{0.8, 0.5}
	val := []float64{0.1, 0.2}
	ent := []float64{0.05, 0.1}
	mask := []bool{true, true}
	loss, err := KILRL24JointLossFromSlices(sur, val, ent, 1.0, 0.01, mask)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	exp := -0.8 + 1.0*0.1 - 0.01*0.05
	exp += -0.5 + 1.0*0.2 - 0.01*0.1
	if !kilrl24AlmostEqual(loss, exp) {
		t.Fatalf("expected %v got %v", exp, loss)
	}
}
