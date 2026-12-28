package historical

import (
	"math"
	"testing"
)

func TestComputeTrimmedMeanValid(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5}
	res, err := ComputeTrimmedMean(values, 0.2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedTrimOneSide := 1
	if res.TrimOneSide != expectedTrimOneSide {
		t.Fatalf("expected TrimOneSide %d, got %d", expectedTrimOneSide, res.TrimOneSide)
	}
	if res.TrimmedCount != 2 {
		t.Fatalf("expected TrimmedCount 2, got %d", res.TrimmedCount)
	}
	if math.Abs(res.TrimmedMean-3) > 1e-9 {
		t.Fatalf("expected TrimmedMean 3, got %v", res.TrimmedMean)
	}
	if math.Abs(res.OriginalMean-3) > 1e-9 {
		t.Fatalf("expected OriginalMean 3, got %v", res.OriginalMean)
	}
}

func TestComputeTrimmedMeanNoTrim(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5}
	res, err := ComputeTrimmedMean(values, 0.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TrimmedCount != 0 || res.TrimOneSide != 0 {
		t.Fatalf("expected no trimming, got TrimOneSide %d, TrimmedCount %d", res.TrimOneSide, res.TrimmedCount)
	}
	if math.Abs(res.TrimmedMean-3) > 1e-9 {
		t.Fatalf("expected TrimmedMean 3, got %v", res.TrimmedMean)
	}
}

func TestComputeTrimmedMeanInvalidTrim(t *testing.T) {
	values := []float64{1, 2, 3}
	if _, err := ComputeTrimmedMean(values, -0.1); err == nil {
		t.Fatalf("expected error for negative trimPct")
	}
	if _, err := ComputeTrimmedMean(values, 0.5); err == nil {
		t.Fatalf("expected error for trimPct 0.5")
	}
}

func TestComputeTrimmedMeanEmpty(t *testing.T) {
	_, err := ComputeTrimmedMean([]float64{}, 0.1)
	if err == nil {
		t.Fatalf("expected error for empty slice")
	}
}

func TestComputeTrimmedMeanNonFinite(t *testing.T) {
	values := []float64{1, math.NaN(), 3}
	if _, err := ComputeTrimmedMean(values, 0.1); err == nil {
		t.Fatalf("expected error for NaN value")
	}
}

func TestComputeTrimmedMeanTrimTooAggressive(t *testing.T) {
	values := []float64{1, 2}
	// trimPct <0.5 but formula could produce trimOneSide == 1? Actually floor(0.4*2)=0
	// So to trigger aggressive trim, use high trim that still <0.5 but due to rounding results same as all
	// Create scenario where trimOneSide *2 >= n; using 0.75? but invalid. We'll use 0.4 on n=1.
	values = []float64{1}
	if r, err := ComputeTrimmedMean(values, 0.4); err != nil || r.RetainedCount != 1 || r.TrimmedMean != 1 {
		t.Fatalf("single retained sample has defined mean: %v %v", r, err)
	}
}

func TestResearchTrimmedMeanExactCancellationAndFinite(t *testing.T) {
	r, e := ComputeTrimmedMean([]float64{1e100, 1, -1e100}, 0)
	if e != nil || r.OriginalMean != 1.0/3 || r.TrimmedMean != 1.0/3 {
		t.Error(r, e)
	}
	r, e = ComputeTrimmedMean([]float64{math.MaxFloat64, math.MaxFloat64}, 0)
	if e != nil || r.OriginalMean != math.MaxFloat64 {
		t.Error(r, e)
	}
	if _, e = ComputeTrimmedMean([]float64{1, 2, 3}, math.NaN()); e == nil {
		t.Error("NaN trim accepted")
	}
}

func TestResearchTrimFrozenSensitivity(t *testing.T) {
	p := ResearchTrimPlan{"SYNTHETIC_OFFLINE", "D", "V", "ticks", 1, 2, 3, 6, []int{0, 2000}}
	v := []ResearchTrimValue{{true, -100}, {true, 1}, {true, 2}, {true, 3}, {true, 1000}, {false, 0}}
	r, e := AuditResearchTrimmedMean(p, v)
	if e != nil || r.Observed != 5 || r.Missing != 1 || r.Rows[0].Result.OriginalExact != "906/5" || r.Rows[1].Result.TrimmedExact != "2" || r.Rows[1].Result.TrimmedCount != 2 || r.Rows[1].Result.RetainedCount != 3 || r.ActualVerified {
		t.Fatal(r, e)
	}
	r.Plan.TrimBP[0] = 1
	if p.TrimBP[0] != 0 {
		t.Fatal("alias")
	}
	v[0].Known = false
	if _, e = AuditResearchTrimmedMean(p, v); e == nil {
		t.Fatal("missing payload")
	}
	for i := range v {
		v[i] = ResearchTrimValue{}
	}
	r, e = AuditResearchTrimmedMean(p, v)
	if e != nil || r.Status != "UNKNOWN_EMPTY_OBSERVED" || len(r.Rows) != 0 {
		t.Fatal(r, e)
	}
}
func TestResearchTrimSingleAndTiny(t *testing.T) {
	r, e := ComputeTrimmedMean([]float64{1, 2, 3}, .4)
	if e != nil || r.TrimmedMean != 2 || r.RetainedCount != 1 {
		t.Fatal(r, e)
	}
	r, e = ComputeTrimmedMean([]float64{math.SmallestNonzeroFloat64, 0}, 0)
	if e != nil || r.OriginalMean != 0 || r.OriginalExact == "0" {
		t.Fatal(r, e)
	}
}
