package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestDetectBreakoutRecovery(t *testing.T) {
	bars := []domain.Bar{
		{OpenTime: 0, CloseTime: 1, Open: 100, High: 105, Low: 100, Close: 102, Instrument: "BTC"},
		{OpenTime: 1, CloseTime: 2, Open: 103, High: 107, Low: 103, Close: 108, Instrument: "BTC"},
		{OpenTime: 2, CloseTime: 3, Open: 101, High: 103, Low: 101, Close: 102, Instrument: "BTC"},
		{OpenTime: 3, CloseTime: 4, Open: 100, High: 104, Low: 100, Close: 99, Instrument: "BTC"},
	}
	k := &KraClassicC185{}
	breakout, recovery, profit := k.Detect(bars, 0.1)
	if !breakout {
		t.Fatalf("expected breakout, got nil")
	}
	if !recovery {
		t.Fatalf("expected recovery, got nil")
	}
	expectedProfit := 99.0 - 108.0 - 0.2
	if profit != expectedProfit {
		t.Fatalf("expected profit %f, got %f", expectedProfit, profit)
	}
}

func TestDetectNoRecovery(t *testing.T) {
	bars := []domain.Bar{
		{OpenTime: 0, CloseTime: 1, Open: 100, High: 105, Low: 100, Close: 102, Instrument: "BTC"},
		{OpenTime: 1, CloseTime: 2, Open: 103, High: 107, Low: 103, Close: 108, Instrument: "BTC"},
		{OpenTime: 2, CloseTime: 3, Open: 106, High: 110, Low: 106, Close: 109, Instrument: "BTC"},
	}
	k := &KraClassicC185{}
	breakout, recovery, _ := k.Detect(bars, 0.1)
	if !breakout {
		t.Fatalf("expected breakout, got empty")
	}
	if recovery {
		t.Fatalf("did NOT expect recovery")
	}
}
