package strategy

import "testing"

// TestSimulateLargeOrderDeterminism ensures that the simulation is
// deterministic: the same order size always gives the same output.
func TestSimulateLargeOrderDeterminism(t *testing.T) {
	size := 50000.0
	result1 := SimulateLargeOrder(size)
	result2 := SimulateLargeOrder(size)

	if result1 != result2 {
		t.Fatalf("simulation results differ: %+v vs %+v", result1, result2)
	}
}

// TestSimulateLargeOrderMetrics validates the linear relationships and
// boundary conditions implemented in the simulation.
func TestSimulateLargeOrderMetrics(t *testing.T) {
	size := 20000.0
	res := SimulateLargeOrder(size)

	expectedSlippage := size * SlippageFactor
	expectedImpact := size * ImpactFactor

	if res.Slippage != expectedSlippage {
		t.Fatalf("slippage mismatch: got %f, want %f", res.Slippage, expectedSlippage)
	}
	if res.Impact != expectedImpact {
		t.Fatalf("impact mismatch: got %f, want %f", res.Impact, expectedImpact)
	}
	if res.FillRate != 1.0 {
		t.Fatalf("fill rate should be 1.0 for order <= MaxVolume, got %f", res.FillRate)
	}
	// Gross estimate is +1 per unit, so net expectation = size - slippage - impact
	expectedNet := size*1.0 - expectedSlippage - expectedImpact
	if res.NetExpectation != expectedNet {
		t.Fatalf("net expectation mismatch: got %f, want %f", res.NetExpectation, expectedNet)
	}
}

// TestSimulateLargeOrderFillRateBoundary checks that for orders larger than
// MaxVolume, the fill rate decreases linearly and never goes below zero.
func TestSimulateLargeOrderFillRateBoundary(t *testing.T) {
	size := MaxVolume * 1.5 // 150% of max
	res := SimulateLargeOrder(size)

	if res.FillRate <= 0 {
		t.Fatalf("fill rate should be positive for size > MaxVolume, got %f", res.FillRate)
	}
	// Expected: 1 - (size-MaxVolume)/MaxVolume = 1 - 0.5 = 0.5
	expectedFill := 1.0 - 0.5
	if res.FillRate != expectedFill {
		t.Fatalf("fill rate mismatch: got %f, want %f", res.FillRate, expectedFill)
	}
}

// TestSimulateLargeOrderNegativeInput ensures negative order sizes are clamped
// to zero and produce zeroed metrics.
func TestSimulateLargeOrderNegativeInput(t *testing.T) {
	size := -1000.0
	res := SimulateLargeOrder(size)

	if res.Slippage != 0 || res.Impact != 0 || res.FillRate != 1.0 || res.NetExpectation != 0 {
		t.Fatalf("negative input should produce zero metrics: %+v", res)
	}
}
