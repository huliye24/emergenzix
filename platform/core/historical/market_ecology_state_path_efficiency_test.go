package historical

import (
	"math"
	"testing"
)

func verifyFloatEq(a, b, tol float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return math.Abs(a-b) <= tol
}

func TestComputePathEfficiencyMonotoneUp(t *testing.T) {
	prices := []float64{100, 110, 120}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NetChange != 20 {
		t.Errorf("net change expected 20 got %v", res.NetChange)
	}
	if res.TotalAbsChange != 20 {
		t.Errorf("total abs change expected 20 got %v", res.TotalAbsChange)
	}
	if !verifyFloatEq(res.UpEfficiency, 1.0, 1e-12) {
		t.Errorf("up efficiency expected 1 got %v", res.UpEfficiency)
	}
	if res.DownEfficiency != 0 {
		t.Errorf("down efficiency expected 0 got %v", res.DownEfficiency)
	}
	if res.Flat {
		t.Errorf("flat should be false")
	}
}

func TestComputePathEfficiencyMonotoneDown(t *testing.T) {
	prices := []float64{120, 110, 100}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NetChange != -20 {
		t.Errorf("net change expected -20 got %v", res.NetChange)
	}
	if res.TotalAbsChange != 20 {
		t.Errorf("total abs change expected 20 got %v", res.TotalAbsChange)
	}
	if !verifyFloatEq(res.DownEfficiency, 1.0, 1e-12) {
		t.Errorf("down efficiency expected 1 got %v", res.DownEfficiency)
	}
	if res.UpEfficiency != 0 {
		t.Errorf("up efficiency expected 0 got %v", res.UpEfficiency)
	}
	if res.Flat {
		t.Errorf("flat should be false")
	}
}

func TestComputePathEfficiencyOscillate(t *testing.T) {
	prices := []float64{100, 110, 90, 110}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NetChange != 10 {
		t.Errorf("net change expected 10 got %v", res.NetChange)
	}
	if res.TotalAbsChange != 50 {
		t.Errorf("total abs change expected 50 got %v", res.TotalAbsChange)
	}
	if !verifyFloatEq(res.UpEfficiency, 0.2, 1e-12) {
		t.Errorf("up efficiency expected 0.2 got %v", res.UpEfficiency)
	}
	if res.DownEfficiency != 0 {
		t.Errorf("down efficiency expected 0 got %v", res.DownEfficiency)
	}
}

func TestComputePathEfficiencyFlat(t *testing.T) {
	prices := []float64{100, 100, 100}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Flat {
		t.Errorf("flat should be true")
	}
	if !math.IsNaN(res.UpEfficiency) || !math.IsNaN(res.DownEfficiency) {
		t.Errorf("efficiencies should be undefined (NaN)")
	}
	if res.TotalAbsChange != 0 {
		t.Errorf("total abs change expected 0 got %v", res.TotalAbsChange)
	}
}

func TestComputePathEfficiencyDifferentNetSameLength(t *testing.T) {
	prices1 := []float64{100, 120, 110} // net 10, sumAbs 30
	prices2 := []float64{100, 130, 110} // net 10, sumAbs 50
	res1, err1 := ComputePathEfficiency(prices1)
	res2, err2 := ComputePathEfficiency(prices2)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected error: %v %v", err1, err2)
	}
	if !verifyFloatEq(res1.UpEfficiency, 10.0/30.0, 1e-12) {
		t.Errorf("res1 up efficiency expected %v got %v", 10.0/30.0, res1.UpEfficiency)
	}
	if !verifyFloatEq(res2.UpEfficiency, 10.0/50.0, 1e-12) {
		t.Errorf("res2 up efficiency expected %v got %v", 10.0/50.0, res2.UpEfficiency)
	}
}

func TestComputePathEfficiencyMirror(t *testing.T) {
	up := []float64{100, 110, 120}
	down := []float64{120, 110, 100}
	resUp, _ := ComputePathEfficiency(up)
	resDown, _ := ComputePathEfficiency(down)
	if !verifyFloatEq(resUp.NetChange, -resDown.NetChange, 1e-12) {
		t.Errorf("net change mirror mismatch %v vs %v", resUp.NetChange, resDown.NetChange)
	}
	if !verifyFloatEq(resUp.TotalAbsChange, resDown.TotalAbsChange, 1e-12) {
		t.Errorf("total abs change mirror mismatch")
	}
}

func TestComputePathEfficiencyInvalidInput(t *testing.T) {
	// insufficient points
	if _, err := ComputePathEfficiency([]float64{100}); err == nil {
		t.Errorf("expected error for single point, got nil")
	}
	// negative price
	if _, err := ComputePathEfficiency([]float64{100, -10, 120}); err == nil {
		t.Errorf("expected error for negative price, got nil")
	}
	// zero price
	if _, err := ComputePathEfficiency([]float64{100, 0, 120}); err == nil {
		t.Errorf("expected error for zero price, got nil")
	}
	// NaN price
	if _, err := ComputePathEfficiency([]float64{100, math.NaN(), 120}); err == nil {
		t.Errorf("expected error for NaN price, got nil")
	}
	// Inf price
	if _, err := ComputePathEfficiency([]float64{100, math.Inf(1), 120}); err == nil {
		t.Errorf("expected error for Inf price, got nil")
	}
}

func TestComputePathEfficiencyExtremeFloats(t *testing.T) {
	prices := []float64{1e308, math.Nextafter(1e308, math.Inf(1))}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// net should be 1, sumAbs should also be 1
	if !verifyFloatEq(res.NetChange, prices[1]-prices[0], 1e-6) {
		t.Errorf("net change expected 1 got %v", res.NetChange)
	}
	if !verifyFloatEq(res.TotalAbsChange, prices[1]-prices[0], 1e-6) {
		t.Errorf("total abs change expected 1 got %v", res.TotalAbsChange)
	}
	if !verifyFloatEq(res.UpEfficiency, 1.0, 1e-12) {
		t.Errorf("up efficiency expected 1 got %v", res.UpEfficiency)
	}
}

func TestComputePathEfficiencyTwoPoints(t *testing.T) {
	prices := []float64{100, 200}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NetChange != 100 {
		t.Errorf("net change expected 100 got %v", res.NetChange)
	}
	if res.TotalAbsChange != 100 {
		t.Errorf("total abs change expected 100 got %v", res.TotalAbsChange)
	}
	if !verifyFloatEq(res.UpEfficiency, 1.0, 1e-12) {
		t.Errorf("up efficiency expected 1 got %v", res.UpEfficiency)
	}
}
