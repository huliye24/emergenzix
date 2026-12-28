package strategy

import "testing"

func TestKRAC083KRAClassicC083_Expansion(t *testing.T) {
	var k = KRAC083NewKRAClassicC083()

	// 1. Positive profit, not frozen => can expand.
	k.SetNetProfit(10.0)
	if !k.CanExpand() {
		t.Errorf("expected expansion allowed when profit > 0 and not frozen")
	}

	// 2. Non-positive profit => cannot expand.
	k1 := KRAC083NewKRAClassicC083()
	k1.SetNetProfit(-5.0)
	if k1.CanExpand() {
		t.Errorf("expected expansion blocked when profit <= 0")
	}

	// 3. Frozen state blocks expansion regardless of profit.
	k2 := KRAC083NewKRAClassicC083()
	k2.SetNetProfit(20.0)
	k2.Freeze()
	if k2.CanExpand() {
		t.Errorf("expected expansion blocked when frozen")
	}

	// 4. Expand error consistency.
	if err := k1.Expand(); err == nil {
		t.Errorf("expected error when expanding with non‑positive profit")
	}
	if err := k.Expand(); err != nil {
		t.Errorf("expected successful expansion, got: %v", err)
	}
}
