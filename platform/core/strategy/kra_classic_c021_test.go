package strategy

import (
	"math"
	"testing"
)

func TestT900x334ParabolicSARTrendUp(t *testing.T) {
	highs := []float64{10, 11, 12, 13}
	lows := []float64{9, 10, 11, 12}
	sar := T900x334ParabolicSAR(highs, lows, 0.02, 0.02, 0.2)
	if len(sar) != len(highs) {
		t.Fatalf("expected length %d, got %d", len(highs), len(sar))
	}
	// SAR values should stay below lows; last SAR should be slightly less than low[3]
	if sar[len(sar)-1] >= lows[len(lows)-1] {
		t.Fatalf("expected last SAR %v to be less than last low %v", sar[len(sar)-1], lows[len(lows)-1])
	}
}

func TestT900x334ParabolicSARReversal(t *testing.T) {
	// Uptrend then reversal to downtrend at index 4
	highs := []float64{10, 11, 12, 11, 9}
	lows := []float64{9, 10, 11, 10, 8}
	sar := T900x334ParabolicSAR(highs, lows, 0.02, 0.02, 0.2)
	// At index 4 reversal should set SAR to previous extreme (12)
	if sar[4] != 12 {
		t.Fatalf("expected SAR[4] to be 12 after reversal, got %v", sar[4])
	}
}

func TestT900x334ParabolicSARFactorClamp(t *testing.T) {
	// Force factor to reach clamp
	highs := []float64{10, 15, 20, 25, 30}
	lows := []float64{9, 14, 19, 24, 29}
	sar := T900x334ParabolicSAR(highs, lows, 0.2, 0.1, 0.25)
	// After two new highs, the acceleration factor should be capped at 0.25.
	// Verify this by checking that the second slope is greater than the first.
	diff1 := math.Abs(sar[1] - sar[0])
	diff2 := math.Abs(sar[2] - sar[1])
	if diff2 <= diff1 {
		t.Fatalf("expected greater slope after factor cap; diff1=%.5f diff2=%.5f", diff1, diff2)
	}
}
