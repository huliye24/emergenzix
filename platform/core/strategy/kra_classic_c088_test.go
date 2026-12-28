package strategy

import "testing"

func TestKRAC088KraClassicC088Basic(t *testing.T) {
	calc := KRAC088NewKraClassicC088()

	// Add first layer
	if err := calc.AddLayer("A", 100); err != nil {
		t.Fatalf("AddLayer A failed: %v", err)
	}
	if got := calc.TotalRisk(); got != 100 {
		t.Fatalf("TotalRisk expected 100, got %v", got)
	}

	// Add second layer
	if err := calc.AddLayer("B", 200); err != nil {
		t.Fatalf("AddLayer B failed: %v", err)
	}
	if got := calc.TotalRisk(); got != 300 {
		t.Fatalf("TotalRisk expected 300, got %v", got)
	}

	// Duplicate layer should error
	if err := calc.AddLayer("A", 50); err == nil {
		t.Fatalf("Expected error on duplicate layer ID")
	}

	// Update a layer
	if err := calc.UpdateLayer("B", 50); err != nil {
		t.Fatalf("UpdateLayer B failed: %v", err)
	}
	if got := calc.TotalRisk(); got != 150 {
		t.Fatalf("TotalRisk expected 150 after update, got %v", got)
	}

	// Remove a layer
	calc.RemoveLayer("A")
	if got := calc.TotalRisk(); got != 50 {
		t.Fatalf("TotalRisk expected 50 after removal, got %v", got)
	}

	// Validate passes
	if err := calc.Validate(); err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
}

func TestKRAC088KraClassicC088NegativeRisk(t *testing.T) {
	calc := KRAC088NewKraClassicC088()

	if err := calc.AddLayer("Neg", -10); err == nil {
		t.Fatalf("Expected error on negative risk")
	}

	if err := calc.UpdateLayer("NonExistent", -5); err == nil {
		t.Fatalf("Expected error on updating non-existent layer")
	}
}
