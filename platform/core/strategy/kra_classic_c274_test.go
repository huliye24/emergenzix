package strategy

import "testing"

func TestDetectHighVolumeNoPriceChange(t *testing.T) {
	// Scenario 1: high volume, static price → expect true
	prices1 := []float64{100, 100, 100, 100}
	volumes1 := []int64{500, 700, 400, 600} // total 2200
	if !DetectHighVolumeNoPriceChange(prices1, volumes1, 2000, 0.01) {
		t.Fatalf("expected true for high volume no price change")
	}

	// Scenario 2: high volume, price change → expect false
	prices2 := []float64{100, 101, 100, 99}
	volumes2 := []int64{500, 700, 400, 600}
	if DetectHighVolumeNoPriceChange(prices2, volumes2, 2000, 0.01) {
		t.Fatalf("expected false for price change")
	}

	// Scenario 3: low volume static → false
	volumes3 := []int64{100, 200}
	if DetectHighVolumeNoPriceChange([]float64{100, 100}, volumes3, 2000, 0.01) {
		t.Fatalf("expected false for low volume")
	}

	// Scenario 4: mismatched length → false
	if DetectHighVolumeNoPriceChange([]float64{100, 100}, []int64{100}, 100, 0.01) {
		t.Fatalf("expected false for length mismatch")
	}

	// Scenario 5: negative volume → false
	if DetectHighVolumeNoPriceChange([]float64{100, 100}, []int64{-5, 10}, 5, 1) {
		t.Fatalf("expected false for negative volume")
	}

	// Scenario 6: negative price tolerance → false
	if DetectHighVolumeNoPriceChange([]float64{100, 100}, []int64{100, 100}, 200, -0.1) {
		t.Fatalf("expected false for negative price tolerance")
	}
}
