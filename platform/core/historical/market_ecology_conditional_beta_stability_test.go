package historical

import (
	"math"
	"testing"
)

func TestME27AnalyzeBetaChanges_ConstantBeta(t *testing.T) {
	beta := []float64{1.2, 1.2, 1.2, 1.2, 1.2, 1.2, 1.2}
	res := ME27AnalyzeBetaChanges("AssetX", "FactorA", "Unit", beta, beta, 0.05)
	if res.Unknown {
		t.Fatalf("expected known result, got unknown: %s", res.Reason)
	}
	if res.Delta != 0 {
		t.Fatalf("expected delta 0, got %f", res.Delta)
	}
}

func TestME27AnalyzeBetaChanges_Threshold(t *testing.T) {
	prev := []float64{1.0, 1.1, 1.0, 0.9, 1.05}
	next := []float64{1.4, 1.5, 1.3, 1.4, 1.35}
	threshold := 0.2
	res := ME27AnalyzeBetaChanges("AssetY", "FactorB", "Unit", prev, next, threshold)
	expectedDelta := math.Round((ME27HandCalcManual(next)-ME27HandCalcManual(prev))*1e6) / 1e6
	if res.Unknown {
		t.Fatalf("expected known result, got unknown: %s", res.Reason)
	}
	if res.Delta == 0 {
		t.Fatalf("expected significant delta, got 0")
	}
	if math.Abs(res.Delta-expectedDelta) > 1e-6 {
		t.Fatalf("delta mismatch: expected %f got %f", expectedDelta, res.Delta)
	}
}

func TestME27AnalyzeBetaChanges_InsufficientSupport(t *testing.T) {
	small := []float64{1.0, 1.1, 1.2}
	res := ME27AnalyzeBetaChanges("AssetZ", "FactorC", "Unit", small, small, 0.1)
	if !res.Unknown {
		t.Fatalf("expected unknown due to low support, got known")
	}
	if res.Support != 3 {
		t.Fatalf("support expected 3, got %d", res.Support)
	}
}

func TestME27AnalyzeBetaChanges_NonFinite(t *testing.T) {
	beta := []float64{1.0, math.NaN(), 1.2}
	res := ME27AnalyzeBetaChanges("AssetN", "FactorN", "Unit", beta, beta, 0.1)
	if !res.Unknown {
		t.Fatalf("expected unknown due to NaN, got known")
	}
}

func TestME27AnalyzeBetaChanges_DifferentWindowLengths(t *testing.T) {
	prev := []float64{1.0, 1.2, 1.1}
	next := []float64{1.2, 1.3}
	res := ME27AnalyzeBetaChanges("AssetW", "FactorW", "Unit", prev, next, 0.05)
	if res.Unknown {
		t.Fatalf("expected known result, got unknown: %s", res.Reason)
	}
	expectedSupport := 2
	if res.Support != expectedSupport {
		t.Fatalf("expected support %d, got %d", expectedSupport, res.Support)
	}
}
