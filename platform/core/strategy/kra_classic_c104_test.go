package strategy

import "testing"

func TestKRAC104FloatProfitMargin_MarginCallTriggered(t *testing.T) {
	fpm := KRAC104NewFloatProfitMargin(1000, 800)
	fpm.ApplyFloatingProfit(300) // equity becomes 700, below maintenance
	if !fpm.IsMarginCall() {
		t.Fatalf("expected margin call to be triggered when equity falls below maintenance")
	}
}

func TestKRAC104FloatProfitMargin_NoMarginCall(t *testing.T) {
	fpm := KRAC104NewFloatProfitMargin(1000, 800)
	fpm.ApplyFloatingProfit(100) // equity becomes 900, above maintenance
	if fpm.IsMarginCall() {
		t.Fatalf("expected no margin call when equity stays above maintenance")
	}
}

func TestKRAC104FloatProfitMargin_ProfitRecovery(t *testing.T) {
	fpm := KRAC104NewFloatProfitMargin(1000, 800)
	fpm.ApplyFloatingProfit(300) // equity 700, margin call
	if !fpm.IsMarginCall() {
		t.Fatalf("expected margin call after large loss")
	}
	fpm.ApplyFloatingProfit(-200) // recover 200
	if fpm.IsMarginCall() {
		t.Fatalf("margin call should remain triggered once called, even after partial recovery")
	}
	if fpm.Equity() != 900 {
		t.Fatalf("expected equity after recovery to be 900, got %f", fpm.Equity())
	}
}
