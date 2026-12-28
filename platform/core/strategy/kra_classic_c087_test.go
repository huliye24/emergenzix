package strategy

import "testing"

func KRAC087floatEquals(a, b float64) bool {
	const eps = 1e-9
	return (a-b) < eps && (b-a) < eps
}

func TestKRAC087KRAClassicC087_PrincipleAndProfitIsolation(t *testing.T) {
	ledger := KRAC087NewKRAClassicC087()
	ledger.InitAccount("acc1", 100000)

	if got := ledger.Available("acc1"); !KRAC087floatEquals(got, 100000) {
		t.Fatalf("expected available 100000, got %v", got)
	}

	// Open a long position: 10 units at price 50.0
	if err := ledger.OpenPosition("acc1", 10, 50.0); err != nil {
		t.Fatalf("open position error: %v", err)
	}

	// Update market price to 60, unrealized profit 10 * (60-50) = 100
	if err := ledger.UpdateMarket("acc1", 60.0); err != nil {
		t.Fatalf("update market error: %v", err)
	}

	if got := ledger.Unrealized("acc1"); !KRAC087floatEquals(got, 100) {
		t.Fatalf("expected unrealized 100, got %v", got)
	}
	if got := ledger.Available("acc1"); !KRAC087floatEquals(got, 100000) {
		t.Fatalf("available should not include unrealized: expected 100000, got %v", got)
	}

	// Close the position at price 65, realized profit 10 * (65-50) = 150
	if err := ledger.ClosePosition("acc1", 65.0); err != nil {
		t.Fatalf("close position error: %v", err)
	}

	if got := ledger.Realized("acc1"); !KRAC087floatEquals(got, 150) {
		t.Fatalf("expected realized 150, got %v", got)
	}
	if got := ledger.Unrealized("acc1"); !KRAC087floatEquals(got, 0) {
		t.Fatalf("expected unrealized 0 after close, got %v", got)
	}
	if got := ledger.Available("acc1"); !KRAC087floatEquals(got, 100150) {
		t.Fatalf("expected available 100150 after realized, got %v", got)
	}
}

func TestKRAC087KRAClassicC087_NegativeProfit(t *testing.T) {
	ledger := KRAC087NewKRAClassicC087()
	ledger.InitAccount("acc2", 50000)

	// Open a short-ish position: 5 units at price 70.0
	if err := ledger.OpenPosition("acc2", 5, 70.0); err != nil {
		t.Fatalf("open position error: %v", err)
	}

	// Market price moves lower to 65 -> unrealized loss 5 * (65-70) = -25
	if err := ledger.UpdateMarket("acc2", 65.0); err != nil {
		t.Fatalf("update market error: %v", err)
	}
	if got := ledger.Unrealized("acc2"); !KRAC087floatEquals(got, -25) {
		t.Fatalf("expected unrealized -25, got %v", got)
	}

	// Close at 60 -> realized loss 5 * (60-70) = -50
	if err := ledger.ClosePosition("acc2", 60.0); err != nil {
		t.Fatalf("close position error: %v", err)
	}
	if got := ledger.Realized("acc2"); !KRAC087floatEquals(got, -50) {
		t.Fatalf("expected realized -50, got %v", got)
	}
	if got := ledger.Available("acc2"); !KRAC087floatEquals(got, 49950) {
		t.Fatalf("expected available 49950, got %v", got)
	}
}
