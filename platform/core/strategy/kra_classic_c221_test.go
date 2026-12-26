package strategy

import "testing"

func TestDetectMarketVSSingle_MarketDeclineZeroDeviation(t *testing.T) {
	market := []float64{-0.02, -0.02, -0.02}
	asset := []float64{-0.02, -0.02, -0.02}
	threshold := 0.01
	decline, dev := DetectMarketVSSingle(market, asset, threshold)
	if !decline {
		t.Fatalf("expected market decline true, got false")
	}
	if len(dev) != len(market) {
		t.Fatalf("expected deviations length %d, got %d", len(market), len(dev))
	}
	for _, d := range dev {
		if d != 0 {
			t.Fatalf("expected zero deviation, got %f", d)
		}
	}
}

func TestDetectMarketVSSingle_NoDecline(t *testing.T) {
	market := []float64{-0.005, -0.004, -0.006}
	asset := []float64{-0.010, -0.012, -0.009}
	threshold := 0.01
	notDecline, dev := DetectMarketVSSingle(market, asset, threshold)
	if notDecline {
		t.Fatalf("expected market decline false, got true")
	}
	if dev != nil && len(dev) != 0 {
		t.Fatalf("expected nil deviations, got %v", dev)
	}
}

func TestDetectMarketVSSingle_DeviationsWithAnomaly(t *testing.T) {
	market := []float64{-0.02, -0.02, -0.02}
	asset := []float64{-0.05, -0.01, -0.03}
	threshold := 0.01
	_, dev := DetectMarketVSSingle(market, asset, threshold)
	if len(dev) != len(market) {
		t.Fatalf("expected deviations length %d, got %d", len(market), len(dev))
	}
	expected := []float64{-0.03, 0.01, -0.01}
	for i, v := range dev {
		if v != expected[i] {
			t.Fatalf("deviation %d expected %f, got %f", i, expected[i], v)
		}
	}
}

func TestStdDeviationsFromMean(t *testing.T) {
	vals := []float64{1, 2, 3, 4, 5}
	std := StdDeviationsFromMean(vals)
	// Calculated standard deviation of 1,2,3,4,5 equals sqrt(2)
	if std <= 1.41 || std >= 1.42 {
		t.Fatalf("expected std ~1.4142, got %f", std)
	}
}

func TestIsAnomalyThreshold(t *testing.T) {
	asset := []float64{0, 0, 0, 0, 10}
	// std dev approx 2.828
	anomaly := IsAnomalyThreshold(10, asset, 3)
	if !anomaly {
		t.Fatalf("expected anomaly true, got false")
	}
}
