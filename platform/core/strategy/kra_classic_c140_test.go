package strategy

import "testing"

func TestKRAC140ExtremeReversal_Detect(t *testing.T) {
	// Controlled price series with clear spikes
	prices := []float64{100, 106, 104, 111, 110}
	threshold := 0.05 // 5%
	exp := []int{1, 3}
	e := KRAC140ExtremeReversal{}
	got := e.Detect(prices, threshold)
	if len(got) != len(exp) {
		t.Fatalf("expected %d reversals, got %d: %v", len(exp), len(got), got)
	}
	for i, v := range exp {
		if got[i] != v {
			t.Fatalf("at index %d expected %d, got %d", i, v, got[i])
		}
	}
}
