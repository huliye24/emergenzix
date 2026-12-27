package strategy

import "testing"

func TestKRAC123KraClassicC123VWAP(t *testing.T) {
	k := KRAC123NewKraClassicC123()
	bars := []KRAC123PriceBar{
		{Open: 100, High: 110, Low: 90, Close: 100, Volume: 10},
		{Open: 100, High: 105, Low: 95, Close: 105, Volume: 10},
	}
	vwap, ok := k.VWAP(bars)
	if !ok {
		t.Fatalf("VWAP calculation failed")
	}
	// Expected calculation follows the same arithmetic as implementation
	bar1Price := (110 + 90 + 100) / 3.0
	bar2Price := (105 + 95 + 105) / 3.0
	expected := (bar1Price*10 + bar2Price*10) / 20.0
	if vwap != expected {
		t.Errorf("unexpected VWAP: got %v, want %v", vwap, expected)
	}
}

func TestKRAC123KraClassicC123IsAnchorFalse(t *testing.T) {
	k := KRAC123NewKraClassicC123()
	bars := []KRAC123PriceBar{
		{Open: 100, High: 110, Low: 90, Close: 100, Volume: 10},
		{Open: 100, High: 105, Low: 95, Close: 105, Volume: 10},
	}
	if k.IsAnchor(bars) {
		t.Errorf("expected anchor to be false when close > vwap*(1+tolerance)")
	}
}

func TestKRAC123KraClassicC123IsAnchorTrue(t *testing.T) {
	k := KRAC123NewKraClassicC123()
	bars := []KRAC123PriceBar{
		{Open: 100, High: 110, Low: 90, Close: 100, Volume: 10},
		{Open: 100, High: 105, Low: 95, Close: 100, Volume: 10},
	}
	if !k.IsAnchor(bars) {
		t.Errorf("expected anchor to be true when close <= vwap*(1+tolerance)")
	}
}

func TestKRAC123KraClassicC123ZeroVolume(t *testing.T) {
	k := KRAC123NewKraClassicC123()
	bars := []KRAC123PriceBar{{Open: 100, High: 110, Low: 90, Close: 100, Volume: 0}}
	vwap, ok := k.VWAP(bars)
	if ok {
		t.Errorf("VWAP should fail with zero total volume, got %v", vwap)
	}
}
