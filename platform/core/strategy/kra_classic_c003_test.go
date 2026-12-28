package strategy

import (
	"math"
	"testing"
)

func TestKRAC003ReflexivityStep_SimpleDeterministic(t *testing.T) {
	m, err := KRAC003NewReflexivityModel(100, 102, 1.5, 100)
	if err != nil {
		t.Fatalf("unexpected error creating model: %v", err)
	}

	// Simulate the expected final state using the same update rules.
	expectedPrice := 100.0
	expectedExpectation := 102.0
	base := 100.0
	for i := 0; i < 10; i++ {
		deltaP := 0.1 * (expectedExpectation - base)
		expectedPrice += deltaP
		expectedExpectation += 0.05 * (expectedPrice - base)
	}

	// Execute the real model.
	for i := 0; i < 10; i++ {
		m.Step()
	}

	const tolerance = 1e-9
	if math.Abs(m.Price-expectedPrice) > tolerance {
		t.Fatalf("unexpected price: got %f, want %f", m.Price, expectedPrice)
	}
	if math.Abs(m.Expectation-expectedExpectation) > tolerance {
		t.Fatalf("unexpected expectation: got %f, want %f", m.Expectation, expectedExpectation)
	}

	if m.MoneySupply != 1.5 {
		t.Fatalf("money supply changed: got %f, want %f", m.MoneySupply, 1.5)
	}

	if math.IsNaN(m.Price) || math.IsInf(m.Price, 0) {
		t.Fatalf("price is NaN or Inf after steps")
	}
	if math.IsNaN(m.Expectation) || math.IsInf(m.Expectation, 0) {
		t.Fatalf("expectation is NaN or Inf after steps")
	}
}

func TestKRAC003ReflexivityStep_ValueChanges(t *testing.T) {
	m, err := KRAC003NewReflexivityModel(100, 100, 1.5, 100)
	if err != nil {
		t.Fatalf("unexpected error creating model: %v", err)
	}

	initPrice := m.Price
	initExpectation := m.Expectation

	m.Step()

	if m.Price != initPrice || m.Expectation != initExpectation {
		t.Fatalf("equilibrium step must not change state")
	}

	m.Expectation = 110
	m.Step()

	if math.Abs(m.Price-initPrice) < 1e-9 {
		t.Fatalf("price did not change after expectation increase")
	}
	if m.Expectation <= initExpectation {
		t.Fatalf("expectation did not increase after step")
	}
}
