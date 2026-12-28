package strategy

import "testing"

func TestEvaluate(t *testing.T) {
	data := []float64{1.0, 0.5, 0.8, 0.3, 0.9}
	cut := 0.7
	res := Evaluate(data, cut)
	if res.ProfitCount != 3 {
		t.Fatalf("expected 3 profit scenarios, got %d", res.ProfitCount)
	}
	if res.LossCount != 2 {
		t.Fatalf("expected 2 loss scenarios, got %d", res.LossCount)
	}
}

