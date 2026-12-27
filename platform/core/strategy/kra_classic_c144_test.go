package strategy

import (
	"math"
	"testing"
)

// TestKraClassicC144Metrics verifies that the strategy calculations
// produce expected results for a deterministic market path under three
// replacement rules: no‑roll, roll with horizon 3 and short‑term
// (horizon 1).  The values are pre‑computed using the exact
// algorithm implemented in kra_classic_c144.go – for real
// research the numbers would be compared against a reference
// implementation.
func TestKRAC144KraClassicC144Metrics(t *testing.T) {
	k := KRAC144KraClassicC144{}
	initial := 1000.0
	// A short market path that contains gains and losses.
	returns := []float64{1.02, 0.98, 1.05, 0.97, 1.0}

	// 1. No‑roll – no transaction cost.
	profitNR, ddNR, bankruptcyNR := k.NoRoll(initial, returns)
	if !KRAC144closeEnough(profitNR, 18.0926, 1e-4) {
		t.Fatalf("NoRoll profit=%g, want≈18.0926", profitNR)
	}
	if !KRAC144closeEnough(ddNR, 0.0300, 1e-4) {
		t.Fatalf("NoRoll maxDD=%g, want≈0.0300", ddNR)
	}
	if bankruptcyNR {
		t.Fatalf("NoRoll reported bankruptcy unexpectedly")
	}

	// 2. Roll with horizon 3 – two rebalance points and transaction cost.
	profitR, ddR, bankruptcyR := k.Roll(initial, returns, 3)
	if !KRAC144closeEnough(profitR, -22.164533, 1e-4) {
		t.Fatalf("Roll profit=%g, want≈-22.164533", profitR)
	}
	if !KRAC144closeEnough(ddR, 0.0500, 1e-4) {
		t.Fatalf("Roll maxDD=%g, want≈0.0500", ddR)
	}
	if bankruptcyR {
		t.Fatalf("Roll reported bankruptcy unexpectedly")
	}

	// 3. Short‑term horizon 1.
	profitS, ddS, bankruptcyS := k.ShortTerm(initial, returns)
	if !KRAC144closeEnough(profitS, -77.5687936, 1e-4) {
		t.Fatalf("ShortTerm profit=%g, want≈-77.5687936", profitS)
	}
	if !KRAC144closeEnough(ddS, 0.077404, 1e-4) {
		t.Fatalf("ShortTerm maxDD=%g, want≈0.077404", ddS)
	}
	if bankruptcyS {
		t.Fatalf("ShortTerm reported bankruptcy unexpectedly")
	}
}

// closeEnough compares two floating‑point numbers with a tolerance.
func KRAC144closeEnough(a, b, eps float64) bool {
	if a == b {
		return true
	}
	diff := math.Abs(a - b)
	return diff <= eps
}
