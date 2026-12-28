package historical

import "testing"

func TestME19AnalyzeDepthCurveStandard(t *testing.T) {
	prices := []float64{100, 101, 102, 103}
	cum := []float64{0, 10, 30, 55}
	res, err := ME19AnalyzeDepthCurve(prices, cum)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 3 {
		t.Fatalf("expected 3 results, got %d", len(res))
	}
	// expected diffs
	expectedDiffs := []float64{10, 20, 25}
	for i, r := range res {
		if r.Diff != expectedDiffs[i] {
			t.Errorf("result[%d] diff expected %f got %f", i, expectedDiffs[i], r.Diff)
		}
		expectedDensity := expectedDiffs[i] * 10000
		if r.Density != expectedDensity {
			t.Errorf("result[%d] density expected %f got %f", i, expectedDensity, r.Density)
		}
		if r.IsZero {
			t.Errorf("expected diff non-zero for result[%d]", i)
		}
	}
}

func TestME19AnalyzeDepthCurveFlat(t *testing.T) {
	prices := []float64{100, 101, 102}
	cum := []float64{0, 10, 10}
	res, err := ME19AnalyzeDepthCurve(prices, cum)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res[0].Diff != 10 || res[1].Diff != 0 {
		t.Errorf("unexpected diffs: %#v", res)
	}
	if !res[1].IsZero {
		t.Errorf("expected second layer to be zero flag")
	}
}

func TestME19AnalyzeDepthCurveErrorNonMonotonic(t *testing.T) {
	prices := []float64{100, 101, 102}
	cum := []float64{0, 20, 15}
	_, err := ME19AnalyzeDepthCurve(prices, cum)
	if err == nil {
		t.Fatalf("expected error for non-monotonic cumulative")
	}
}

func TestME19AnalyzeDepthCurveErrorZeroDeltaPrice(t *testing.T) {
	prices := []float64{100, 100, 101}
	cum := []float64{0, 5, 10}
	_, err := ME19AnalyzeDepthCurve(prices, cum)
	if err == nil {
		t.Fatalf("expected error for zero delta price")
	}
}

func TestME19AnalyzeDepthCurveErrorLengthMismatch(t *testing.T) {
	prices := []float64{100, 101}
	cum := []float64{0, 10, 20}
	_, err := ME19AnalyzeDepthCurve(prices, cum)
	if err == nil {
		t.Fatalf("expected error for length mismatch")
	}
}
