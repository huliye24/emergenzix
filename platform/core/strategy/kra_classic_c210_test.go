package strategy

import "testing"

func TestK210TradeCalculations(t *testing.T) {
	k := NewK210()
	t.Run("bull higher than bear", func(t *testing.T) {
		bull := 100.0
		bear := 95.0
		cost, profit := k.Trade(bull, bear)
		expectedCost := 0.001 * (bull + bear)
		expectedProfit := bull - bear - expectedCost
		if cost != expectedCost {
			t.Fatalf("expected cost %f got %f", expectedCost, cost)
		}
		if profit != expectedProfit {
			t.Fatalf("expected profit %f got %f", expectedProfit, profit)
		}
	})

	t.Run("equal prices", func(t *testing.T) {
		bull := 100.0
		bear := 100.0
		cost, profit := k.Trade(bull, bear)
		expectedCost := 0.001 * (bull + bear)
		if cost != expectedCost {
			t.Fatalf("expected cost %f got %f", expectedCost, cost)
		}
		if profit != -expectedCost { // bull==bear so profit should be -cost
			t.Fatalf("expected profit %f got %f", -expectedCost, profit)
		}
	})

	t.Run("bear higher than bull", func(t *testing.T) {
		bull := 90.0
		bear := 95.0
		cost, profit := k.Trade(bull, bear)
		expectedCost := 0.001 * (bull + bear)
		expectedProfit := bull - bear - expectedCost
		if cost != expectedCost {
			t.Fatalf("expected cost %f got %f", expectedCost, cost)
		}
		if profit != expectedProfit {
			t.Fatalf("expected profit %f got %f", expectedProfit, profit)
		}
	})
}
