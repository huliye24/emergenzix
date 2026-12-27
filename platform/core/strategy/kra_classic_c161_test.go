package strategy

import (
	"strings"
	"testing"
)

func TestKRAC161KRAClassicC161_Evaluate_Exclusion(t *testing.T) {
	kra := KRAC161KRAClassicC161{Threshold: 0.9}
	events := []KRAC161FundamentalEvent{
		{Symbol: "AAPL", Score: 0.8},
		{Symbol: "GOOGL", Score: 1.2},
		{Symbol: "MSFT", Score: 0.85},
	}

	dec := kra.Evaluate(events)
	if !dec.Excluded {
		t.Fatalf("expected exclusion due to GOOGL score exceeding threshold, got %+v", dec)
	}
	if len(dec.Reasons) != 1 {
		t.Fatalf("expected one exclusion reason, got %d: %+v", len(dec.Reasons), dec.Reasons)
	}
	if !strings.Contains(dec.Reasons[0], "GOOGL") {
		t.Fatalf("reason should reference GOOGL, got %s", dec.Reasons[0])
	}
}

func TestKRAC161KRAClassicC161_Evaluate_NoExclusion(t *testing.T) {
	kra := KRAC161KRAClassicC161{Threshold: 0.7}
	events := []KRAC161FundamentalEvent{
		{Symbol: "AAPL", Score: 0.5},
		{Symbol: "GOOGL", Score: 0.6},
	}

	dec := kra.Evaluate(events)
	if dec.Excluded {
		t.Fatalf("unexpected exclusion: %+v", dec)
	}
	if len(dec.Reasons) != 0 {
		t.Fatalf("expected no reasons, got %v", dec.Reasons)
	}
}
