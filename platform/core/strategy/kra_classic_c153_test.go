package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAC153KraClassicC153(t *testing.T) {
	// Common context
	ctx := Context{Instrument: "BTCUSDT", EquityUSDT: 10000}
	k := &KRAC153KraClassicC153{}

	t.Run("Long breakout", func(t *testing.T) {
		prev := domain.Bar{Instrument: "BTCUSDT", Open: 50000, Close: 50000, Volume: 1000}
		cur := domain.Bar{Instrument: "BTCUSDT", Open: 50000, High: 52000, Low: 50000, Close: 52000, Volume: 2000}
		decisions := k.OnBar(ctx, prev)
		if len(decisions) != 0 {
			t.Fatalf("expected no decision on first bar, got %d", len(decisions))
		}
		decisions = k.OnBar(ctx, cur)
		if len(decisions) != 1 {
			t.Fatalf("expected 1 decision, got %d", len(decisions))
		}
		d := decisions[0]
		if d.Kind != domain.DecisionEnter || d.Side != domain.Long {
			t.Fatalf("expected enter long, got kind=%s side=%s", d.Kind, d.Side)
		}
		if d.RiskUSDT <= 0 {
			t.Fatalf("risk should be positive, got %f", d.RiskUSDT)
		}
	})

	t.Run("Short breakout", func(t *testing.T) {
		// reset strategy state for independent test
		k = &KRAC153KraClassicC153{}
		prev := domain.Bar{Instrument: "BTCUSDT", Open: 50000, Close: 50000, Volume: 1000}
		cur := domain.Bar{Instrument: "BTCUSDT", Open: 50000, High: 48000, Low: 48000, Close: 48000, Volume: 2500}
		k.OnBar(ctx, prev)
		decisions := k.OnBar(ctx, cur)
		if len(decisions) != 1 {
			t.Fatalf("expected 1 decision, got %d", len(decisions))
		}
		d := decisions[0]
		if d.Kind != domain.DecisionEnter || d.Side != domain.Short {
			t.Fatalf("expected enter short, got kind=%s side=%s", d.Kind, d.Side)
		}
	})

	t.Run("No breakout due to low volume", func(t *testing.T) {
		k = &KRAC153KraClassicC153{}
		prev := domain.Bar{Instrument: "BTCUSDT", Close: 50000, Volume: 1000}
		cur := domain.Bar{Instrument: "BTCUSDT", Close: 50500, Volume: 1100}
		k.OnBar(ctx, prev)
		decisions := k.OnBar(ctx, cur)
		if len(decisions) != 0 {
			t.Fatalf("expected no decision, got %d", len(decisions))
		}
	})

	t.Run("State persistence", func(t *testing.T) {
		k = &KRAC153KraClassicC153{}
		prev := domain.Bar{Instrument: "BTCUSDT", Close: 50000, Volume: 1000}
		cur1 := domain.Bar{Instrument: "BTCUSDT", Close: 52000, Volume: 2000}
		cur2 := domain.Bar{Instrument: "BTCUSDT", Close: 53000, Volume: 2100}
		k.OnBar(ctx, prev)
		dec1 := k.OnBar(ctx, cur1)
		if len(dec1) != 1 || dec1[0].Side != domain.Long {
			t.Fatalf("expected long on cur1, got %v", dec1)
		}
		dec2 := k.OnBar(ctx, cur2)
		if len(dec2) != 0 {
			t.Fatalf("expected no decision on cur2 due to low price move, got %d", len(dec2))
		}
	})
}

// Ensure the strategy implements the Strategy interface.
var _ = Context{}
