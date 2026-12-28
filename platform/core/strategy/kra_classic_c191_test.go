package strategy

import "testing"

func TestSimulatePosition_NoLiquidation(t *testing.T) {
    entry := 10000.0
    qty := 1.0
    prices := []float64{9900, 9800, 9700}
    pnl, liquidated, steps := SimulatePosition(entry, qty, prices)
    if liquidated {
        t.Fatalf("expected no liquidation, got liquidated")
    }
    expectedPnl := (9900.0-10000.0)+(9800.0-10000.0)+(9700.0-10000.0)
    if pnl != expectedPnl {
        t.Fatalf("unexpected pnl: got %v want %v", pnl, expectedPnl)
    }
    if steps != len(prices) {
        t.Fatalf("expected steps %d, got %d", len(prices), steps)
    }
}

func TestSimulatePosition_Liquidation(t *testing.T) {
    entry := 10000.0
    qty := 1.0
    prices := []float64{9000, 8000, 7000}
    pnl, liquidated, steps := SimulatePosition(entry, qty, prices)
    if !liquidated {
        t.Fatalf("expected liquidation")
    }
    // liquidation should occur at second step:
    expectedPnl := (9000.0-10000.0)+(8000.0-10000.0)
    if pnl != expectedPnl {
        t.Fatalf("unexpected pnl: got %v want %v", pnl, expectedPnl)
    }
    if steps != 2 {
        t.Fatalf("expected steps 2, got %d", steps)
    }
}
