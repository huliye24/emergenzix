package strategy

import "testing"

func TestKRAC006SelectClosestPair(t *testing.T) {
	markets := []KRAC006Market{
		{Symbol: "BTC", Price: 100.0},
		{Symbol: "ETH", Price: 90.0},
		{Symbol: "LTC", Price: 102.0},
	}
	pair := KRAC006SelectClosestPair(markets)
	if pair.Asset1 != "ETH" || pair.Asset2 != "BTC" {
		t.Fatalf("expected pair ETH-BTC, got %s-%s", pair.Asset1, pair.Asset2)
	}
	if pair.Distance != 10.0 {
		t.Fatalf("expected distance 10.0, got %f", pair.Distance)
	}
}

func TestKRAC006SelectClosestPair_TieBreak(t *testing.T) {
	markets := []KRAC006Market{
		{Symbol: "A", Price: 0},
		{Symbol: "B", Price: 10},
		{Symbol: "C", Price: 10},
	}
	// two ties: A-B (10) and A-C (10). Lexicographic order should pick A-B.
	pair := KRAC006SelectClosestPair(markets)
	if pair.Asset1 != "A" || pair.Asset2 != "B" {
		t.Fatalf("expected pair A-B, got %s-%s", pair.Asset1, pair.Asset2)
	}
}

func TestKRAC006SelectClosestPair_PanicOnSingle(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic with single market")
		}
	}()
	markets := []KRAC006Market{{Symbol: "ONLY", Price: 50}}
	_ = KRAC006SelectClosestPair(markets)
}
