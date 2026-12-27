package strategy

import (
	"math"
	"testing"
)

func kilev04BuildScores(count int, factors []float64, targets []float64) []KILEV04Score {
	// Assumes len(factors)==len(targets)==count
	scores := make([]KILEV04Score, count)
	for i := 0; i < count; i++ {
		scores[i] = KILEV04Score{
			AssetID: "id" + string(rune('a'+i)),
			Factor:  factors[i],
			Target:  targets[i],
		}
	}
	return scores
}

func TestKILEV04QuantileMonotonicity_Increasing(t *testing.T) {
	scores := []KILEV04Score{
		{AssetID: "a", Factor: 1, Target: 10},
		{AssetID: "b", Factor: 2, Target: 20},
		{AssetID: "c", Factor: 3, Target: 30},
	}
	res, err := KILEV04QuantileMonotonicity(scores, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Monotonic {
		t.Fatalf("expected monotonic true, got false")
	}
	if len(res.CountPerBin) != 2 || res.CountPerBin[0] != 1 || res.CountPerBin[1] != 2 {
		t.Fatalf("expected auto bins [1 2], got counts %v", res.CountPerBin)
	}
	if math.Abs(res.TopMinusBottom-15) > 1e-12 {
		t.Fatalf("expected top-bottom difference 15, got %v", res.TopMinusBottom)
	}
}

func TestKILEV04QuantileMonotonicity_Decreasing(t *testing.T) {
	scores := []KILEV04Score{
		{AssetID: "a", Factor: 1, Target: 30},
		{AssetID: "b", Factor: 2, Target: 20},
		{AssetID: "c", Factor: 3, Target: 10},
	}
	res, err := KILEV04QuantileMonotonicity(scores, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Monotonic {
		t.Fatalf("expected monotonic false due to decreasing targets")
	}
}

func TestKILEV04QuantileMonotonicity_AllTies(t *testing.T) {
	scores := []KILEV04Score{
		{AssetID: "a", Factor: 5, Target: 10},
		{AssetID: "b", Factor: 5, Target: 20},
		{AssetID: "c", Factor: 5, Target: 30},
	}
	res, err := KILEV04QuantileMonotonicity(scores, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Monotonic {
		t.Fatalf("expected monotonic true on single bin")
	}
	if res.CountPerBin[0] != 3 {
		t.Fatalf("expected all in single bin, got %v", res.CountPerBin)
	}
}

func TestKILEV04QuantileMonotonicity_Cutpoints(t *testing.T) {
	scores := []KILEV04Score{
		{AssetID: "a", Factor: 1, Target: 10},
		{AssetID: "b", Factor: 2, Target: 20},
		{AssetID: "c", Factor: 3, Target: 30},
		{AssetID: "d", Factor: 4, Target: 40},
	}
	// custom cutpoints create 3 bins
	res, err := KILEV04QuantileMonotonicity(scores, []float64{2, 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Monotonic && len(res.CountPerBin) == 3 && res.CountPerBin[0] == 1 && res.CountPerBin[1] == 1 && res.CountPerBin[2] == 2 {
		//expected monotonic because targets increase monotically
	} else {
		t.Fatalf("expected monotonic true with proper counts, got %+v", res)
	}
	if math.Abs(res.TopMinusBottom-25) > 1e-12 {
		t.Fatalf("unexpected top‑bottom difference, got %v", res.TopMinusBottom)
	}
}

func TestKILEV04QuantileMonotonicity_EmptyBin(t *testing.T) {
	scores := []KILEV04Score{
		{AssetID: "a", Factor: 1, Target: 10},
		{AssetID: "b", Factor: 4, Target: 40},
	}
	res, err := KILEV04QuantileMonotonicity(scores, []float64{2, 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.CountPerBin[1] != 0 {
		t.Fatalf("expected empty middle bin count 0, got %d", res.CountPerBin[1])
	}
	if !math.IsNaN(res.MeanTargetPerBin[1]) {
		t.Fatalf("expected NaN mean for empty bin, got %v", res.MeanTargetPerBin[1])
	}
}

func TestKILEV04QuantileMonotonicity_NonFinite(t *testing.T) {
	scores := []KILEV04Score{
		{AssetID: "a", Factor: math.NaN(), Target: 10},
	}
	_, err := KILEV04QuantileMonotonicity(scores, nil)
	if err == nil {
		t.Fatalf("expected error for non‑finite factor")
	}
}
