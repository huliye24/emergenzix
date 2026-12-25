package historical

import (
	"math"
	"testing"
)

// Helper for approximate equality
func Lab222C5FloatEq(a, b, eps float64) bool { return math.Abs(a-b) <= eps }

func TestLab222C5MinimumNotionalFeasibility(t *testing.T) {
	base := Lab222C5SizingInput{Equity: 1000, Price: 100, Step: 1, MinNotional: 1000, FeeRate: 0, SlippageRate: 0}
	res, err := Lab222C5AuditSizing(base)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Feasible || res.Qty != 10 || res.Notional != 1000 || res.CashAfter != 0 {
		t.Fatalf("exact minimum notional boundary rejected: %+v", res)
	}
	base.MinNotional = 1001
	res, err = Lab222C5AuditSizing(base)
	if err != nil {
		t.Fatal(err)
	}
	if res.Feasible || res.Reason != "below_min_notional" || res.Qty == 0 {
		t.Fatalf("below-minimum case misclassified: %+v", res)
	}
	base = Lab222C5SizingInput{Equity: 99, Price: 100, Step: 1, MinNotional: 0}
	res, err = Lab222C5AuditSizing(base)
	if err != nil {
		t.Fatal(err)
	}
	if res.Feasible || res.Reason != "below_step" || res.Qty != 0 {
		t.Fatalf("insufficient cash did not yield zero-trade skip: %+v", res)
	}
	// Rounding: 250/100 permits two whole one-unit steps, not 2.5.
	base = Lab222C5SizingInput{Equity: 250, Price: 100, Step: 1, MinNotional: 0}
	res, err = Lab222C5AuditSizing(base)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Feasible || res.Qty != 2 || res.Notional != 200 {
		t.Fatalf("quantity step rounding wrong: %+v", res)
	}
	// Fees and slippage consume the exact remaining cash boundary.
	base = Lab222C5SizingInput{Equity: 102, Price: 100, Step: 1, FeeRate: 0.01, SlippageRate: 0.01}
	res, err = Lab222C5AuditSizing(base)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Feasible || res.Qty != 1 || res.Cost != 2 || res.CashAfter != 0 {
		t.Fatalf("fee/slippage boundary wrong: %+v", res)
	}
	base.Equity = 101.99
	res, err = Lab222C5AuditSizing(base)
	if err != nil {
		t.Fatal(err)
	}
	if res.Feasible {
		t.Fatalf("balance below notional+cost was accepted: %+v", res)
	}
	if _, err := Lab222C5AuditSizing(Lab222C5SizingInput{Equity: math.NaN(), Price: 100, Step: 1}); err == nil {
		t.Fatal("NaN sizing input accepted")
	}
}

func TestLab222C5RoundTrip(t *testing.T) {
	l := NewLab222C5(10000, 0) // zero funding for simplicity

	// Buy 0.1 BTC at 50000 with fee 5, no slippage/impact
	if err := l.Buy(50000, 0.1, 5, 0, 0); err != nil {
		t.Fatalf("buy failed: %v", err)
	}

	// Apply 1 day of funding (none expected)
	if cost, _ := l.ApplyFunding(1); cost != 0 {
		t.Fatalf("expected zero funding cost, got %f", cost)
	}

	// Sell at 51000 with fee 5
	tr, err := l.Sell(51000, 0.1, 5, 0, 0)
	if err != nil {
		t.Fatalf("sell failed: %v", err)
	}

	expectedPNL := (51000-50000)*0.1 - 5 - 5
	if !Lab222C5FloatEq(tr.RealizedPNL, expectedPNL, 1e-6) {
		t.Fatalf("expected PnL %f, got %f", expectedPNL, tr.RealizedPNL)
	}

	if l.CurrentPosition() != 0 {
		t.Fatalf("expected closed position, got %f", l.CurrentPosition())
	}

	expectedCash := 10000 - (50000*0.1 + 5) + (51000*0.1 - 5) // 10000 - 5005 + 5095 = 10090
	if !Lab222C5FloatEq(l.CurrentCash(), expectedCash, 1e-6) {
		t.Fatalf("expected cash %f, got %f", expectedCash, l.CurrentCash())
	}
}

func TestLab222C5Funding(t *testing.T) {
	l := NewLab222C5(10000, 0.001) // per unit per period

	l.Buy(100, 10, 0, 0, 0) // cost 1000
	if l.CurrentCash() != 9000 {
		t.Fatalf("unexpected cash after buy: %f", l.CurrentCash())
	}

	cost, err := l.ApplyFunding(1)
	if err != nil {
		t.Fatalf("apply funding error: %v", err)
	}
	expectedCost := 0.001 * 1 * math.Abs(10)
	if !Lab222C5FloatEq(cost, expectedCost, 1e-9) {
		t.Fatalf("expected funding cost %f, got %f", expectedCost, cost)
	}
	if !Lab222C5FloatEq(l.CurrentCash(), 9000-expectedCost, 1e-9) {
		t.Fatalf("cash after funding mismatch, got %f", l.CurrentCash())
	}
}

func TestLab222C5PartialExit(t *testing.T) {
	l := NewLab222C5(20000, 0.002)
	l.Buy(200, 5, 0, 0, 0) // cost 1000

	// Sell half
	tr, err := l.Sell(250, 2.5, 0, 0, 0)
	if err != nil {
		t.Fatalf("sell failed: %v", err)
	}
	// Realised PnL: (250-200)*2.5 = 125
	if !Lab222C5FloatEq(tr.RealizedPNL, 125, 1e-6) {
		t.Fatalf("unexpected realised PnL: %f", tr.RealizedPNL)
	}

	if l.CurrentPosition() != 2.5 {
		t.Fatalf("remaining position expected 2.5, got %f", l.CurrentPosition())
	}

	// Funding on remaining position for 2 periods
	cost, _ := l.ApplyFunding(2)
	expectedCost := 0.002 * 2 * math.Abs(2.5)
	if !Lab222C5FloatEq(cost, expectedCost, 1e-9) {
		t.Fatalf("funding cost mismatch %f vs %f", cost, expectedCost)
	}
}

func TestLab222C5InvalidQty(t *testing.T) {
	l := NewLab222C5(5000, 0)
	if err := l.Buy(100, -1, 0, 0, 0); err == nil {
		t.Fatalf("expected error for negative buy quantity")
	}
	if err := l.Buy(100, 51, 0, 0, 0); err == nil {
		t.Fatalf("expected error for insufficient cash")
	}
	if l.CurrentCash() != 5000 || l.CurrentPosition() != 0 {
		t.Fatal("rejected buy mutated ledger")
	}
	if err := l.Buy(100, 1, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Sell(90, 2, 0, 0, 0); err == nil {
		t.Fatalf("expected error when selling more than position")
	}
}

func TestLab222C5Reconcile(t *testing.T) {
	l := NewLab222C5(1000, 0.5)
	if err := l.BuyFill(100, 2, Lab222C5Costs{Fee: 2, Spread: 1, Slippage: 2, Impact: 1}); err != nil {
		t.Fatal(err)
	}
	if err := l.BuyFill(120, 2, Lab222C5Costs{Fee: 2, Spread: 1, Slippage: 2, Impact: 1, Embedded: true}); err != nil {
		t.Fatal(err)
	}
	if l.CurrentCash() != 552 {
		t.Fatal("embedded execution costs charged twice")
	}
	if f, e := l.ApplyFunding(1); e != nil || f != 2 {
		t.Fatal(f, e)
	}
	a, e := l.Sell(130, 2, 1, 1, 0)
	if e != nil || a.EntryPrice != 110 || a.Funding != 1 || a.EntryFee != 2 || a.ExitFee != 1 || a.RealizedPNL != 33 {
		t.Fatal(a, e)
	}
	if f, e := l.ApplyFunding(2); e != nil || f != 2 {
		t.Fatal(f, e)
	}
	if eq, e := l.Equity(120); e != nil || eq != 1046 || l.CurrentCash() != 806 {
		t.Fatal(eq, e)
	}
	b, e := l.Sell(120, 2, 1, 0, 0)
	if e != nil || b.Funding != 3 || b.RealizedPNL != 12 || l.CurrentCash() != 1045 || l.CurrentCash()-1000 != a.RealizedPNL+b.RealizedPNL {
		t.Fatal(b, e)
	}
}
func TestLab222C5RejectNonfinite(t *testing.T) {
	l := NewLab222C5(100, 0)
	for _, v := range []float64{math.Inf(1), math.NaN()} {
		if l.Buy(v, 1, 0, 0, 0) == nil || l.CurrentCash() != 100 {
			t.Fatal("bad fill")
		}
		if _, err := l.Equity(v); err == nil {
			t.Fatal("bad mark")
		}
	}
}
