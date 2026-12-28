package strategy

import "testing"

func TestKRAC061BasisDifferences(t *testing.T) {
	snap := KRAC061KraClassicC061Snapshot{MarkPrice: 100, IndexPrice: 95, TradePrice: 90}
	if got := snap.MarkIndex(); got != 5 {
		t.Fatalf("MarkIndex expected 5, got %v", got)
	}
	if got := snap.MarkTrade(); got != 10 {
		t.Fatalf("MarkTrade expected 10, got %v", got)
	}
	if got := snap.IndexTrade(); got != 5 {
		t.Fatalf("IndexTrade expected 5, got %v", got)
	}
}

func TestKRAC061CompareBasisExpansion(t *testing.T) {
	prev := KRAC061KraClassicC061Snapshot{MarkPrice: 100, IndexPrice: 95, TradePrice: 90}
	curr := KRAC061KraClassicC061Snapshot{MarkPrice: 110, IndexPrice: 100, TradePrice: 95}
	expIndex, expTrade, regIndex, regTrade := KRAC061CompareBasis(&prev, &curr)
	if !expIndex || !expTrade {
		t.Fatalf("expected expansion: expIndex=%v expTrade=%v", expIndex, expTrade)
	}
	if regIndex || regTrade {
		t.Fatalf("did not expect regression: regIndex=%v regTrade=%v", regIndex, regTrade)
	}
}

func TestKRAC061CompareBasisRegression(t *testing.T) {
	prev := KRAC061KraClassicC061Snapshot{MarkPrice: 110, IndexPrice: 100, TradePrice: 95}
	curr := KRAC061KraClassicC061Snapshot{MarkPrice: 100, IndexPrice: 95, TradePrice: 90}
	expIndex, expTrade, regIndex, regTrade := KRAC061CompareBasis(&prev, &curr)
	if !regIndex || !regTrade {
		t.Fatalf("expected regression: regIndex=%v regTrade=%v", regIndex, regTrade)
	}
	if expIndex || expTrade {
		t.Fatalf("did not expect expansion: expIndex=%v expTrade=%v", expIndex, expTrade)
	}
}
