package strategy

import "testing"

// TestNewSimulation verifies that a simulation can be instantiated and that
// its fields are set according to the input parameters.
func TestNewSimulation(t *testing.T) {
	price := 100.0
	spread := 0.03
	risk := 10.0

	sim := NewSimulation(price, spread, risk)

	if sim.Price == 0 {
		t.Fatalf("price should be set")
	}
	if sim.Spread != spread {
		t.Fatalf("spread mismatch: expected %v got %v", spread, sim.Spread)
	}
	if sim.Risked != risk {
		t.Fatalf("risk mismatch: expected %v got %v", risk, sim.Risked)
	}
}
