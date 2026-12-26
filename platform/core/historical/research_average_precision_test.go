package historical

import (
	"math"
	"testing"
)

func c176AlmostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestAveragePrecisionPerfect(t *testing.T) {
	scores := []float64{10, 9, 8, 7}
	labels := []bool{true, false, true, false}
	res, err := AveragePrecision(scores, labels)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !c176AlmostEqual(res.AP, 0.8333333333333334, 1e-9) {
		t.Fatalf("expected AP 0.8333333333 got %v", res.AP)
	}
}

func TestAveragePrecisionReverse(t *testing.T) {
	scores := []float64{1, 2, 3, 4}
	labels := []bool{false, false, true, true}
	res, err := AveragePrecision(scores, labels)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !c176AlmostEqual(res.AP, 1.0, 1e-12) {
		t.Fatalf("expected AP 1.0 for reverse ranking, got %v", res.AP)
	}
}

func TestAveragePrecisionAllTied(t *testing.T) {
	scores := []float64{5, 5, 5, 5, 5}
	labels := []bool{true, false, true, false, false}
	res, err := AveragePrecision(scores, labels)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedBaseline := 2.0 / 5.0
	if !c176AlmostEqual(res.AP, expectedBaseline, 1e-12) {
		t.Fatalf("expected AP %v got %v", expectedBaseline, res.AP)
	}
}

func TestAveragePrecisionAllPositive(t *testing.T) {
	scores := []float64{8, 7, 6, 5}
	labels := []bool{true, true, true, true}
	res, err := AveragePrecision(scores, labels)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NMinus != 0 {
		t.Fatalf("expected 0 negatives got %d", res.NMinus)
	}
	if !c176AlmostEqual(res.AP, 1.0, 1e-12) {
		t.Fatalf("expected AP 1.0 got %v", res.AP)
	}
}

func TestAveragePrecisionNoPositive(t *testing.T) {
	scores := []float64{1, 2, 3}
	labels := []bool{false, false, false}
	_, err := AveragePrecision(scores, labels)
	if err == nil {
		t.Fatalf("expected error for no positives")
	}
}

func TestAveragePrecisionRarePositive(t *testing.T) {
	scores := []float64{}
	labels := []bool{}
	for i := 0; i < 999; i++ {
		scores = append(scores, float64(i))
		labels = append(labels, false)
	}
	scores = append(scores, 1000.0)
	labels = append(labels, true)
	res, err := AveragePrecision(scores, labels)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NPlus != 1 || res.NMinus != 999 {
		t.Fatalf("unexpected counts %+v", res)
	}
	// The single positive is at the top of scores, so AP = 1.0
	if !c176AlmostEqual(res.AP, 1.0, 1e-12) {
		t.Fatalf("expected AP 1.0 got %v", res.AP)
	}
}

func TestAveragePrecisionInvalidScore(t *testing.T) {
	scores := []float64{math.NaN(), 1.0}
	labels := []bool{true, false}
	_, err := AveragePrecision(scores, labels)
	if err == nil {
		t.Fatalf("expected error for NaN score")
	}
}

func TestAveragePrecisionGroupedTieHand(t *testing.T) {
	scores := []float64{0.9, 0.8, 0.8, 0.7}
	labels := []bool{true, false, true, false}
	res, err := AveragePrecision(scores, labels)
	if err != nil {
		t.Fatal(err)
	}
	if !c176AlmostEqual(res.AP, 0.8333333333333334, 1e-9) {
		t.Fatalf("AP=%v", res.AP)
	}
	if len(res.Rows) != 3 {
		t.Fatalf("rows=%d want 3", len(res.Rows))
	}
	if res.Rows[0].Threshold != 0.9 || res.Rows[1].Threshold != 0.8 || res.Rows[2].Threshold != 0.7 {
		t.Fatalf("thresholds=%+v", res.Rows)
	}
}
func TestAveragePrecisionSinglePositiveRows(t *testing.T) {
	res, err := AveragePrecision([]float64{0.5, 0.1}, []bool{true, false})
	if err != nil {
		t.Fatal(err)
	}
	if !c176AlmostEqual(res.AP, 1.0, 1e-12) {
		t.Fatalf("AP=%v", res.AP)
	}
	if len(res.Rows) == 0 {
		t.Fatal("single-positive shortcut must populate Rows")
	}
}
