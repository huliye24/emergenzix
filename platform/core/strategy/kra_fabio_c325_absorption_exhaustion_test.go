package strategy

import "testing"

func TestKRAFABIOC325DiagnoseAbsorptionCandidate(t *testing.T) {
	in := KRAFABIOC325AbsorptionExhaustionInput{
		FrozenZone:        []float64{1.0, 1.0},
		PriorAggression:   10.0,
		CurrentAggression: 9.0,
		PricePath:         []float64{100.0, 100.0, 100.0},
		QuoteCoverage:     1.0,
		Tick:              0.01,
		KRAFABIOC325Thresholds: KRAFABIOC325Thresholds{
			AbsorptionAggThreshold: 5.0,
			ExhaustionAggDecrease:  0.0,
		},
		EventAvailableCutoff: 0.0,
	}
	res := KRAFABIOC325DiagnoseAbsorptionExhaustion(in)
	if res.Status != KRAFABIOC325DiagnosisStatusAbsorption {
		t.Fatalf("expected absorption, got %s", res.Status.String())
	}
	if res.AbsorptionScore != 1.0 {
		t.Fatalf("expected absorption score 1.0, got %f", res.AbsorptionScore)
	}
	if res.ExhaustionScore != 0.0 {
		t.Fatalf("expected exhaustion score 0.0, got %f", res.ExhaustionScore)
	}
}

func TestKRAFABIOC325DiagnoseExhaustionCandidate(t *testing.T) {
	in := KRAFABIOC325AbsorptionExhaustionInput{
		FrozenZone:        []float64{1.0, 1.0},
		PriorAggression:   10.0,
		CurrentAggression: 3.0,
		PricePath:         []float64{100.0, 100.0, 100.0},
		QuoteCoverage:     1.0,
		Tick:              0.01,
		KRAFABIOC325Thresholds: KRAFABIOC325Thresholds{
			AbsorptionAggThreshold: 20.0,
			ExhaustionAggDecrease:  5.0,
		},
		EventAvailableCutoff: 0.0,
	}
	res := KRAFABIOC325DiagnoseAbsorptionExhaustion(in)
	if res.Status != KRAFABIOC325DiagnosisStatusExhaustion {
		t.Fatalf("expected exhaustion, got %s", res.Status.String())
	}
	if res.AbsorptionScore != 0.0 {
		t.Fatalf("expected absorption score 0.0, got %f", res.AbsorptionScore)
	}
	if res.ExhaustionScore != 1.0 {
		t.Fatalf("expected exhaustion score 1.0, got %f", res.ExhaustionScore)
	}
}

func TestKRAFABIOC325DiagnoseNeither(t *testing.T) {
	in := KRAFABIOC325AbsorptionExhaustionInput{
		FrozenZone:        []float64{1.0, 1.0},
		PriorAggression:   3.0,
		CurrentAggression: 2.5,
		PricePath:         []float64{100.0, 101.0},
		QuoteCoverage:     1.0,
		Tick:              0.01,
		KRAFABIOC325Thresholds: KRAFABIOC325Thresholds{
			AbsorptionAggThreshold: 5.0,
			ExhaustionAggDecrease:  5.0,
		},
		EventAvailableCutoff: 0.0,
	}
	res := KRAFABIOC325DiagnoseAbsorptionExhaustion(in)
	if res.Status != KRAFABIOC325DiagnosisStatusNeither {
		t.Fatalf("expected neither, got %s", res.Status.String())
	}
}

func TestKRAFABIOC325DiagnoseUnknown(t *testing.T) {
	in := KRAFABIOC325AbsorptionExhaustionInput{
		FrozenZone: []float64{},
	}
	res := KRAFABIOC325DiagnoseAbsorptionExhaustion(in)
	if res.Status != KRAFABIOC325DiagnosisStatusUnknown {
		t.Fatalf("expected unknown, got %s", res.Status.String())
	}
}

func TestKRAFABIOC325DiagnoseConflict(t *testing.T) {
	in := KRAFABIOC325AbsorptionExhaustionInput{
		FrozenZone:        []float64{1.0, 1.0},
		PriorAggression:   10.0,
		CurrentAggression: 3.0,
		PricePath:         []float64{100.0, 100.0},
		QuoteCoverage:     1.0,
		Tick:              0.01,
		KRAFABIOC325Thresholds: KRAFABIOC325Thresholds{
			AbsorptionAggThreshold: 5.0,
			ExhaustionAggDecrease:  5.0,
		},
	}
	res := KRAFABIOC325DiagnoseAbsorptionExhaustion(in)
	if res.Status != KRAFABIOC325DiagnosisStatusConflict {
		t.Fatalf("expected conflict, got %s", res.Status.String())
	}
	if res.AbsorptionScore != 1.0 || res.ExhaustionScore != 1.0 {
		t.Fatalf("expected both scores 1.0, got %+v", res)
	}
}
