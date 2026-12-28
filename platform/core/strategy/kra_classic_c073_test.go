package strategy

import (
	"math"
	"testing"
)

func TestKRAC073ComputeNeutrality(t *testing.T) {
	btc := []float64{1, 2, 3, 4, 5}
	market := []float64{1, 2, 3, 4, 5}
	res, err := KRAC073ComputeNeutrality(btc, market)
	if err != nil {
		t.Fatal("unexpected error: ", err)
	}
	if math.Abs(res.PearsonCorrelation-1) > 1e-9 {
		t.Fatalf("expected correlation 1, got %f", res.PearsonCorrelation)
	}

	btcRev := []float64{1, 2, 3, 4, 5}
	marketRev := []float64{5, 4, 3, 2, 1}
	res, err = KRAC073ComputeNeutrality(btcRev, marketRev)
	if err != nil {
		t.Fatal("unexpected error: ", err)
	}
	if math.Abs(res.PearsonCorrelation+1) > 1e-9 {
		t.Fatalf("expected correlation -1, got %f", res.PearsonCorrelation)
	}

	// test unequal lengths error
	_, err = KRAC073ComputeNeutrality([]float64{1, 2}, []float64{1})
	if err == nil {
		t.Fatal("expected error for unequal lengths")
	}
}
