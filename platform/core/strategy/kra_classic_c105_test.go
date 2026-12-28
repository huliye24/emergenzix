package strategy

import "testing"

func TestKRAC105KraClassicC105_Run(t *testing.T) {
	s := KRAC105KraClassicC105{Delta: 1}
	prices := []float64{100, 101, 102, 101, 100, 99, 100, 99}
	expected := []float64{0, 1, 1, 0, 0, 0, 1, 0}
	got := s.Run(prices)
	if len(got) != len(expected) {
		t.Fatalf("length mismatch: got %d, want %d", len(got), len(expected))
	}
	for i, v := range got {
		if v != expected[i] {
			t.Fatalf("at index %d: got %v, want %v", i, v, expected[i])
		}
	}
}
