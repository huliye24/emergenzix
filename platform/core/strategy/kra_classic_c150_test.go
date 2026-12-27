package strategy

import (
	"math"
	"testing"
)

func KRAC150approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKRAC150ComputeEMA(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5}
	period := 3
	expected := []float64{1, 1.5, 2.25, 3.125, 4.0625}
	ema := KRAC150ComputeEMA(data, period)
	if len(ema) != len(expected) {
		t.Fatalf("lengths differ: got %d, want %d", len(ema), len(expected))
	}
	for i, v := range ema {
		if !KRAC150approxEqual(v, expected[i], 1e-9) {
			t.Fatalf("ema[%d]=%f, expected %f", i, v, expected[i])
		}
	}
}

func TestKRAC150DetectBandConvergence(t *testing.T) {
	upper := []float64{5, 6, 7}
	lower := []float64{4, 5, 6}
	// threshold that should detect convergence
	if !KRAC150DetectBandConvergence(upper, lower, 2) {
		t.Fatalf("expected convergence with threshold 2")
	}
	// threshold too small to detect
	if KRAC150DetectBandConvergence(upper, lower, 0.5) {
		t.Fatalf("did not expect convergence with threshold 0.5")
	}
	// mismatched slice lengths
	if KRAC150DetectBandConvergence(upper, []float64{1, 2}, 1) {
		t.Fatalf("should return false for mismatched lengths")
	}
}

func TestKRAC150VolumeMovingAverage(t *testing.T) {
	vol := []float64{10, 20, 30, 40}
	period := 3
	expected := []float64{10, 15, 20, 30}
	avg := KRAC150VolumeMovingAverage(vol, period)
	if len(avg) != len(expected) {
		t.Fatalf("lengths differ: got %d, want %d", len(avg), len(expected))
	}
	for i, v := range avg {
		if !KRAC150approxEqual(v, expected[i], 1e-9) {
			t.Fatalf("avg[%d]=%f, expected %f", i, v, expected[i])
		}
	}
}

func TestKRAC150VolumeChangePerc(t *testing.T) {
	vol := []float64{10, 20, 40, 0, 2}
	expected := []float64{0, 1.0, 1.0, -1.0, math.NaN()}
	pct := KRAC150VolumeChangePerc(vol)
	if len(pct) != len(expected) {
		t.Fatalf("lengths differ")
	}
	for i, v := range pct {
		ev := expected[i]
		if math.IsNaN(ev) {
			if !math.IsNaN(v) {
				t.Fatalf("expected NaN at %d", i)
			}
		} else {
			if !KRAC150approxEqual(v, ev, 1e-9) {
				t.Fatalf("pct[%d]=%f, expected %f", i, v, ev)
			}
		}
	}
}

func TestKRAC150CompareEMAAndVolume(t *testing.T) {
	emaSeries := []float64{1, 2, 3, 3.9, 5}
	singleEMA := []float64{1, 2, 3, 4, 5}
	volPerc := []float64{0, 0, 0, 0.15, 0.2}
	if !KRAC150CompareEMAAndVolume(emaSeries, singleEMA, 0.1, volPerc, 0.1) {
		t.Fatalf("expected true when within epsilon and volume above threshold")
	}
	if KRAC150CompareEMAAndVolume(emaSeries, singleEMA, 0.1, volPerc, 0.3) {
		t.Fatalf("expected false when volume threshold not met")
	}
}
