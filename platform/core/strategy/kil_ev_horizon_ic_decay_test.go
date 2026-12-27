package strategy

import (
	"math"
	"testing"
)

func TestKILEV05ComputeICDecay(t *testing.T) {
	preds := map[int][]float64{
		1:  {1, 2, 3, 4, 5},
		4:  {1, 2, 3},
		24: {1},
	}
	labs := map[int][]float64{
		1:  {5, 4, 3, 2, 1},
		4:  {1, 2, 3, 4},
		24: {},
	}

	res := KILEV05ComputeICDecay(preds, labs)

	if len(res) != 3 {
		t.Fatalf("expected 3 horizons, got %d", len(res))
	}

	// Horizon 1
	h1 := res[0]
	if h1.Horizon != 1 {
		t.Errorf("expected horizon 1, got %d", h1.Horizon)
	}
	if h1.Support != 5 {
		t.Errorf("expected support 5 for horizon 1, got %d", h1.Support)
	}
	if !math.IsNaN(h1.IC) && math.Abs(h1.IC-(-1.0)) > 1e-9 {
		t.Errorf("expected IC -1 for horizon 1, got %v", h1.IC)
	}
	if !math.IsNaN(h1.RankIC) && math.Abs(h1.RankIC-(-1.0)) > 1e-9 {
		t.Errorf("expected RankIC -1 for horizon 1, got %v", h1.RankIC)
	}
	if h1.Unknown {
		t.Errorf("horizon 1 should not be unknown")
	}

	// Horizon 4
	h4 := res[1]
	if h4.Horizon != 4 {
		t.Errorf("expected horizon 4, got %d", h4.Horizon)
	}
	if h4.Support != 3 {
		t.Errorf("expected support 3 for horizon 4, got %d", h4.Support)
	}
	if !math.IsNaN(h4.IC) && math.Abs(h4.IC-1.0) > 1e-9 {
		t.Errorf("expected IC 1 for horizon 4, got %v", h4.IC)
	}
	if !math.IsNaN(h4.RankIC) && math.Abs(h4.RankIC-1.0) > 1e-9 {
		t.Errorf("expected RankIC 1 for horizon 4, got %v", h4.RankIC)
	}
	if h4.Unknown {
		t.Errorf("horizon 4 should not be unknown")
	}

	// Horizon 24
	h24 := res[2]
	if h24.Horizon != 24 {
		t.Errorf("expected horizon 24, got %d", h24.Horizon)
	}
	if h24.Support != 0 {
		t.Errorf("expected support 0 for horizon 24, got %d", h24.Support)
	}
	if !math.IsNaN(h24.IC) {
		t.Errorf("expected NaN IC for horizon 24, got %v", h24.IC)
	}
	if !math.IsNaN(h24.RankIC) {
		t.Errorf("expected NaN RankIC for horizon 24, got %v", h24.RankIC)
	}
	if !h24.Unknown {
		t.Errorf("horizon 24 should be unknown")
	}
}
