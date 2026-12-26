package strategy

import "testing"

func TestKRAClassicC192_Score(t *testing.T) {
	k := &KRAClassicC192{}
	btc := []float64{100, 110, 120}
	eth := []float64{200, 210, 220}

	score, err := k.Score(btc, eth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := float64(100+110+120)/3.0 - float64(200+210+220)/3.0
	if score != expected {
		t.Fatalf("score mismatch: got %v, want %v", score, expected)
	}
}

func TestComputeMean_Empty(t *testing.T) {
	if _, err := ComputeMean(nil); err == nil {
		t.Fatal("expected error for empty slice, got nil")
	}
}
