package strategy

import "testing"

func TestKRAFABIOC326DetectUpBreakout(t *testing.T) {
	candles := []KRAFABIOC326Candle{
		{Open: 1, High: 105, Low: 95, Close: 102},
		{Open: 102, High: 110, Low: 101, Close: 109},
		{Open: 109, High: 120, Low: 108, Close: 115},
		{Open: 115, High: 125, Low: 114, Close: 128}, // breakout
	}
	cfg := KRAFABIOC326BreakoutConfig{KRAFABIOC326Direction: KRAFABIOC326DirectionUp, FrozenCandles: 2, TradeEvidence: false}
	res, err := KRAFABIOC326DetectIVB(candles, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Breakout {
		t.Fatalf("expected breakout, got none")
	}
	if res.KRAFABIOC326Direction != KRAFABIOC326DirectionUp {
		t.Fatalf("expected direction up, got %s", res.KRAFABIOC326Direction)
	}
	if res.Price != 128 {
		t.Fatalf("expected breakout price 128, got %f", res.Price)
	}
}

func TestKRAFABIOC326DetectDownBreakout(t *testing.T) {
	candles := []KRAFABIOC326Candle{
		{Open: 1, High: 120, Low: 90, Close: 115},
		{Open: 115, High: 118, Low: 91, Close: 112},
		{Open: 112, High: 117, Low: 85, Close: 80}, // breakout down
	}
	cfg := KRAFABIOC326BreakoutConfig{KRAFABIOC326Direction: KRAFABIOC326DirectionDown, FrozenCandles: 2, TradeEvidence: true}
	res, err := KRAFABIOC326DetectIVB(candles, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Breakout {
		t.Fatalf("expected breakout, got none")
	}
	if res.KRAFABIOC326Direction != KRAFABIOC326DirectionDown {
		t.Fatalf("expected direction down, got %s", res.KRAFABIOC326Direction)
	}
	if res.Price != 80 {
		t.Fatalf("expected breakout price 80, got %f", res.Price)
	}
	if res.Evidence != "order" {
		t.Fatalf("expected evidence 'order', got %s", res.Evidence)
	}
}

func TestKRAFABIOC326NoBreakout(t *testing.T) {
	candles := []KRAFABIOC326Candle{
		{Open: 1, High: 110, Low: 90, Close: 105},
		{Open: 105, High: 112, Low: 95, Close: 107},
		{Open: 107, High: 115, Low: 106, Close: 110},
	}
	cfg := KRAFABIOC326BreakoutConfig{KRAFABIOC326Direction: KRAFABIOC326DirectionUp, FrozenCandles: 2, TradeEvidence: false}
	res, err := KRAFABIOC326DetectIVB(candles, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Breakout {
		t.Fatalf("expected no breakout, got one at %f", res.Price)
	}
}

func TestKRAFABIOC326InvalidInput(t *testing.T) {
	candles := []KRAFABIOC326Candle{{Open: 1, High: 100, Low: 90, Close: 95}}
	cfg := KRAFABIOC326BreakoutConfig{KRAFABIOC326Direction: KRAFABIOC326DirectionUp, FrozenCandles: 5, TradeEvidence: false}
	_, err := KRAFABIOC326DetectIVB(candles, cfg)
	if err == nil {
		t.Fatalf("expected error for insufficient candles")
	}
	cfg = KRAFABIOC326BreakoutConfig{KRAFABIOC326Direction: "sideways", FrozenCandles: 1, TradeEvidence: false}
	_, err = KRAFABIOC326DetectIVB(candles, cfg)
	if err == nil {
		t.Fatalf("expected error for unsupported direction")
	}
}
