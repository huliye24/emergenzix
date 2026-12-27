package strategy

import "testing"

func TestKILEV08ComputeBreakEven_ProfitPositive(t *testing.T) {
	ev := KILEV08TradeEvidence{Gross: 10000, Cost: 3000, Fees: 200, Slippage: 100, SignedFunding: 0, Quantity: 5}
	rate, err := KILEV08ComputeBreakEven(&ev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := (ev.Gross - ev.Cost - ev.Fees - ev.Slippage + ev.SignedFunding) / ev.Quantity
	if rate != expected {
		t.Errorf("rate mismatch: got %v want %v", rate, expected)
	}
}

func TestKILEV08ComputeBreakEven_NegativeNet(t *testing.T) {
	ev := KILEV08TradeEvidence{Gross: 5000, Cost: 4000, Fees: 200, Slippage: 3000, SignedFunding: 0, Quantity: 3}
	_, err := KILEV08ComputeBreakEven(&ev)
	if err == nil {
		t.Fatalf("expected error for negative net, got nil")
	}
}

func TestKILEV08ComputeBreakEven_ZeroQuantity(t *testing.T) {
	ev := KILEV08TradeEvidence{Gross: 5000, Cost: 1000, Fees: 100, Slippage: 50, SignedFunding: 0, Quantity: 0}
	_, err := KILEV08ComputeBreakEven(&ev)
	if err == nil {
		t.Fatalf("expected error due to zero quantity, got nil")
	}
}

func TestKILEV08ComputeBreakEven_DuplicateFees(t *testing.T) {
	ev := KILEV08TradeEvidence{Gross: 1000, Cost: 100, Fees: 1500, Slippage: 10, SignedFunding: 0, Quantity: 1}
	_, err := KILEV08ComputeBreakEven(&ev)
	if err == nil {
		t.Fatalf("expected error due to fees exceeding gross, got nil")
	}
}

func TestKILEV08NumberFormatter_Clamp(t *testing.T) {
	tooLarge := 2e6
	clamped := KILEV08NumberFormatter(tooLarge)
	if clamped != 1e6 {
		t.Fatalf("expected clamped value 1e6, got %v", clamped)
	}
	tooSmall := -3e6
	clampedNeg := KILEV08NumberFormatter(tooSmall)
	if clampedNeg != -1e6 {
		t.Fatalf("expected clamped value -1e6, got %v", clampedNeg)
	}
}
