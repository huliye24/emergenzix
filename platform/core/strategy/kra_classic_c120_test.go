package strategy

import "testing"

func TestKRAC120ClassicC120Analyze_Breakout(t *testing.T) {
	btc := []KRAC120PricePoint{{Price: 100}, {Price: 110}, {Price: 105}}
	eth := []KRAC120PricePoint{{Price: 200}, {Price: 210}, {Price: 205}}
	// synthetic peaks higher than BTC or ETH
	synthetic := []KRAC120PricePoint{{Price: 120}, {Price: 115}, {Price: 130}}

	c := &KRAC120ClassicC120{}
	res := c.Analyze(btc, eth, synthetic)
	if !res.Breakout {
		t.Fatalf("expected breakout true, got false")
	}
	if res.Exhaustion {
		t.Fatalf("expected exhaustion false, got true")
	}
}

func TestKRAC120ClassicC120Analyze_Exhaustion(t *testing.T) {
	btc := []KRAC120PricePoint{{Price: 100}, {Price: 110}, {Price: 105}}
	eth := []KRAC120PricePoint{{Price: 200}, {Price: 210}, {Price: 205}}
	// synthetic draws lower than BTC or ETH
	synthetic := []KRAC120PricePoint{{Price: 90}, {Price: 95}, {Price: 85}}

	c := &KRAC120ClassicC120{}
	res := c.Analyze(btc, eth, synthetic)
	if res.Breakout {
		t.Fatalf("expected breakout false, got true")
	}
	if !res.Exhaustion {
		t.Fatalf("expected exhaustion true, got false")
	}
}

func TestKRAC120ClassicC120Analyze_Both(t *testing.T) {
	btc := []KRAC120PricePoint{{Price: 100}, {Price: 110}, {Price: 105}}
	eth := []KRAC120PricePoint{{Price: 200}, {Price: 210}, {Price: 205}}
	synthetic := []KRAC120PricePoint{{Price: 120}, {Price: 90}, {Price: 85}}

	c := &KRAC120ClassicC120{}
	res := c.Analyze(btc, eth, synthetic)
	if !res.Breakout {
		t.Fatalf("expected breakout true, got false")
	}
	if !res.Exhaustion {
		t.Fatalf("expected exhaustion true, got false")
	}
}

func TestKRAC120ClassicC120Analyze_NoExtremes(t *testing.T) {
	btc := []KRAC120PricePoint{{Price: 100}, {Price: 110}, {Price: 105}}
	eth := []KRAC120PricePoint{{Price: 200}, {Price: 210}, {Price: 205}}
	synthetic := []KRAC120PricePoint{{Price: 102}, {Price: 105}, {Price: 108}}

	c := &KRAC120ClassicC120{}
	res := c.Analyze(btc, eth, synthetic)
	if res.Breakout || res.Exhaustion {
		t.Fatalf("expected neither breakout nor exhaustion, got %+v", res)
	}
}
