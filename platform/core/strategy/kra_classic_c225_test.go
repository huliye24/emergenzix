package strategy

import (
	"math"
	"testing"
)

func TestSimulateC225_NoLiquidation(t *testing.T) {
	prices := []TradeEntry{{Price: 100}, {Price: 90}, {Price: 95}, {Price: 85}}
	res := SimulateC225(prices)
	expectedDD := 0.15 // 15% drawdown from peak 100 to 85
	if math.Abs(res.MaxDrawdown-expectedDD) > 1e-9 {
		t.Fatalf("expected MaxDrawdown %.2f, got %.2f", expectedDD, res.MaxDrawdown)
	}
	if res.ForcedLiquidation {
		t.Fatalf("expected no forced liquidation, got true")
	}
}

func TestSimulateC225_ForLiquidation(t *testing.T) {
	prices := []TradeEntry{{Price: 100}, {Price: 40}}
	res := SimulateC225(prices)
	expectedDD := 0.6 // 60% drawdown from peak 100 to 40
	if math.Abs(res.MaxDrawdown-expectedDD) > 1e-9 {
		t.Fatalf("expected MaxDrawdown %.2f, got %.2f", expectedDD, res.MaxDrawdown)
	}
	if !res.ForcedLiquidation {
		t.Fatalf("expected forced liquidation, got false")
	}
}

func TestSimulateC225_Empty(t *testing.T) {
	res := SimulateC225([]TradeEntry{})
	if res.MaxDrawdown != 0 || res.ForcedLiquidation {
		t.Fatalf("expected zero drawdown and no liquidation on empty input")
	}
}
