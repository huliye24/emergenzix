package strategy

import "testing"

func TestKRAC157DoublePanicTrigger_Activated(t *testing.T) {
	params := KRAC157DoublePanicParams{FearThreshold: 70.0, VolThreshold: 0.2}
	input := KRAC157DoublePanicInput{FearIndex: 80.0, Volatility: 0.25}
	if !KRAC157DoublePanicTrigger(input, params) {
		t.Fatalf("expected trigger to be true when both indices exceed thresholds")
	}
}

func TestKRAC157DoublePanicTrigger_Inactive(t *testing.T) {
	params := KRAC157DoublePanicParams{FearThreshold: 70.0, VolThreshold: 0.2}
	input := KRAC157DoublePanicInput{FearIndex: 60.0, Volatility: 0.25}
	if KRAC157DoublePanicTrigger(input, params) {
		t.Fatalf("expected trigger to be false when fear index is below threshold")
	}

	input = KRAC157DoublePanicInput{FearIndex: 80.0, Volatility: 0.15}
	if KRAC157DoublePanicTrigger(input, params) {
		t.Fatalf("expected trigger to be false when volatility below threshold")
	}
}
