package historical

import "testing"

func kildnedn22Boolptr(b bool) *bool { return &b }

func TestKILDNEDN22KildNedn22ComputeMetrics(t *testing.T) {
	decisions := []KILDNEDN22Decision{
		{Confidence: 0.9, Prediction: kildnedn22Boolptr(true), Label: kildnedn22Boolptr(true)},   // 1
		{Confidence: 0.8, Prediction: kildnedn22Boolptr(false), Label: kildnedn22Boolptr(false)}, // 2
		{Confidence: 0.4, Prediction: nil, Label: kildnedn22Boolptr(true)},                       // 3
		{Confidence: 0.96, Prediction: nil, Label: nil},                                          // 4
		{Confidence: 0.95, Prediction: kildnedn22Boolptr(false), Label: nil},                     // 5
		{Confidence: 0.7, Prediction: kildnedn22Boolptr(true), Label: kildnedn22Boolptr(false)},  // 6
	}

	thresholds := []float64{0.0, 0.5, 0.8, 0.94}
	metrics, err := KILDNEDN22ComputeMetrics(decisions, thresholds)
	if err != nil {
		t.Fatalf("ComputeMetrics returned error: %v", err)
	}
	if len(metrics) != len(thresholds) {
		t.Fatalf("expected %d metrics, got %d", len(thresholds), len(metrics))
	}

	// Helper to find metric for threshold
	find := func(th float64) KILDNEDN22ThresholdMetrics {
		for _, m := range metrics {
			if m.Threshold == th {
				return m
			}
		}
		t.Fatalf("metric for threshold %v not found", th)
		return KILDNEDN22ThresholdMetrics{}
	}

	// 0.0 and 0.5 should be identical
	m0 := find(0.0)
	m05 := find(0.5)
	if m0.Coverage != 1.0 || m05.Coverage != 1.0 || m0.ErrorRate != 0.25 || m05.ErrorRate != 0.25 {
		t.Errorf("threshold 0.0 or 0.5 metrics wrong: %+v %+v", m0, m05)
	}
	// coverage 1, error 0.25, correct abst F=0.5, unnecessary abst=0.25
	if m0.CorrectAbstentionRate != 0.5 || m0.UnnecessaryAbstentionRate != 0.25 {
		t.Errorf("threshold 0.0 incorrect Abst rates: %+v", m0)
	}

	// threshold 0.8
	m08 := find(0.8)
	if m08.Coverage != 0.75 || m08.ErrorRate != 0.0 {
		t.Errorf("threshold 0.8 coverage/error wrong: %+v", m08)
	}
	if m08.CorrectAbstentionRate != 0.5 || m08.UnnecessaryAbstentionRate != 0.5 {
		t.Errorf("threshold 0.8 abst rates wrong: %+v", m08)
	}

	// threshold 0.94
	m094 := find(0.94)
	if m094.Coverage != 0.25 || m094.ErrorRate != 0.0 {
		t.Errorf("threshold 0.94 coverage/error wrong: %+v", m094)
	}
	if m094.CorrectAbstentionRate != 0.5 || m094.UnnecessaryAbstentionRate != 1.0 {
		t.Errorf("threshold 0.94 abst rates wrong: %+v", m094)
	}

	// baseline answer all
	baseAns := KILDNEDN22BaselineAnswerAll(decisions)
	if baseAns.Coverage != 1.0 || baseAns.ErrorRate != 0.25 {
		t.Errorf("Baseline answer-all metrics wrong: %+v", baseAns)
	}

	// baseline abstain all
	baseAbs := KILDNEDN22BaselineAbstainAll(decisions)
	if baseAbs.CorrectAbstentionRate != 1.0 {
		t.Errorf("Baseline abstain-all correct abstention rate wrong: %v", baseAbs.CorrectAbstentionRate)
	}
}
