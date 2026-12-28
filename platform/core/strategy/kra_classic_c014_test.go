package strategy

import (
	"testing"
	"time"
)

func TestT900x327KraClassicC014_NoBreakout(t *testing.T) {
	s := T900x327NewKraClassicC014(3, 5.0)
	bars := []T900x327Bar{
		{Time: time.Unix(0, 0), Open: 100, High: 105, Low: 95, Close: 100},
		{Time: time.Unix(60, 0), Open: 100, High: 106, Low: 94, Close: 104},
		{Time: time.Unix(120, 0), Open: 104, High: 107, Low: 93, Close: 106},
		{Time: time.Unix(180, 0), Open: 106, High: 108, Low: 92, Close: 107},
	}
	if s.BreakoutSignal(bars) {
		t.Fatalf("expected no breakout")
	}
}

func TestT900x327KraClassicC014_AboveBreakout(t *testing.T) {
	s := T900x327NewKraClassicC014(3, 5.0)
	bars := []T900x327Bar{
		{Time: time.Unix(0, 0), Open: 100, High: 105, Low: 95, Close: 100},
		{Time: time.Unix(60, 0), Open: 100, High: 106, Low: 94, Close: 104},
		{Time: time.Unix(120, 0), Open: 104, High: 107, Low: 93, Close: 106},
		// Breakout above: close > maxHigh + Gap (107+5=112)
		{Time: time.Unix(180, 0), Open: 106, High: 112, Low: 92, Close: 112},
	}
	if !s.BreakoutSignal(bars) {
		t.Fatalf("expected breakout above")
	}
}

func TestT900x327KraClassicC014_BelowBreakout(t *testing.T) {
	s := T900x327NewKraClassicC014(3, 5.0)
	bars := []T900x327Bar{
		{Time: time.Unix(0, 0), Open: 100, High: 105, Low: 95, Close: 100},
		{Time: time.Unix(60, 0), Open: 100, High: 106, Low: 94, Close: 104},
		{Time: time.Unix(120, 0), Open: 104, High: 107, Low: 93, Close: 106},
		// Breakout below: close < minLow - Gap (93-5=88)
		{Time: time.Unix(180, 0), Open: 104, High: 107, Low: 80, Close: 80},
	}
	if !s.BreakoutSignal(bars) {
		t.Fatalf("expected breakout below")
	}
}
