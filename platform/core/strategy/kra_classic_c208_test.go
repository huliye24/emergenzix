package strategy

import (
	"math"
	"testing"
)

func TestClassicC208_Analyze(t *testing.T) {
	c := &ClassicC208{}
	term := map[string]float64{
		"1M": 0.20,
		"3M": 0.22,
		"6M": 0.25,
	}
	res := c.Analyze(term)
	if math.Abs(res.NearDeviation-0.02) > 1e-12 {
		t.Errorf("expected NearDeviation 0.02, got %v", res.NearDeviation)
	}
	if math.Abs(res.FarDeviation-0.03) > 1e-12 {
		t.Errorf("expected FarDeviation 0.03, got %v", res.FarDeviation)
	}
}
