package strategy

import "testing"

func TestDetectFalseBreakout(t *testing.T) {
	// Case 1: false breakout present
	prices1 := []float64{100, 101, 102, 103, 104, 110, 98, 97}
	if !DetectFalseBreakout(prices1, 5, 0.05, 3) {
		t.Errorf("expected false breakout detection\nBut got false")
	}

	// Case 2: no breakout
	prices2 := []float64{100, 101, 102, 103, 104, 108, 109, 110}
	if DetectFalseBreakout(prices2, 5, 0.05, 3) {
		t.Errorf("expected no false breakout detection\nBut got true")
	}

	// Case 3: breakout but no reversal within lookback
	prices3 := []float64{100, 101, 102, 103, 104, 110, 111, 112}
	if DetectFalseBreakout(prices3, 5, 0.05, 3) {
		t.Errorf("expected no false breakout detection\nBut got true")
	}

	// Case 4: insufficient data length
	prices4 := []float64{100, 101, 102}
	if DetectFalseBreakout(prices4, 5, 0.05, 3) {
		t.Errorf("expected no detection due to short data\nBut got true")
	}
}
