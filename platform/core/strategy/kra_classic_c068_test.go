package strategy

import "testing"

func TestKRAC068SimulateCascade_NoCascade(t *testing.T) {
	exps := []float64{0.5, 0.3, 0.7}
	cascade, err := KRAC068SimulateCascade(exps, 1.0)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if cascade != 0 {
		t.Fatalf("expected 0 cascade, got %v", cascade)
	}
}

func TestKRAC068SimulateCascade_WithCascade(t *testing.T) {
	exps := []float64{1.2, 0.8, 1.5}
	cascade, err := KRAC068SimulateCascade(exps, 1.0)
	if err == nil {
		t.Fatalf("expected cascade error")
	}
	if cascade != 0.7 {
		t.Fatalf("expected cascade 0.7, got %v", cascade)
	}
}
