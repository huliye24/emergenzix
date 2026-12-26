package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAClassicC265_NewHigh(t *testing.T) {
	strategy := NewKRAClassicC265(3)

	// Historical bars.
	hist := []domain.Bar{{Instrument: "BTCUSDT", High: 110, Close: 100},
		{Instrument: "BTCUSDT", High: 110, Close: 105},
		{Instrument: "BTCUSDT", High: 112, Close: 102}}

	// Current bar beats the high of the window.
	bar := domain.Bar{Instrument: "BTCUSDT", High: 115, Close: 115}

	if !strategy.NewHigh(bar, hist) {
		t.Fatalf("expected current bar to be a new high, got false")
	}

	// Current bar lower than max high.
	bar.Low = 100
	bar.High = 111
	if strategy.NewHigh(bar, hist) {
		t.Fatalf("expected current bar not to be a new high, got true")
	}
}

func TestKRAClassicC265_Decision(t *testing.T) {
	strategy := NewKRAClassicC265(3)

	hist := []domain.Bar{{Instrument: "BTCUSDT", High: 110, Close: 100},
		{Instrument: "BTCUSDT", High: 110, Close: 105},
		{Instrument: "BTCUSDT", High: 112, Close: 102}}

	bar := domain.Bar{Instrument: "BTCUSDT", High: 115, Close: 115}
	d := strategy.Decision(bar, hist)
	if d.Kind != domain.DecisionEnter || d.Side != domain.Long {
		t.Fatalf("expected enter decision, got %+v", d)
	}

	bar.High = 111
	d = strategy.Decision(bar, hist)
	if d.Kind != domain.DecisionWait || d.Side != domain.Flat {
		t.Fatalf("expected wait decision, got %+v", d)
	}
}
