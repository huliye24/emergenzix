package strategy

import "testing"

func TestNetProfitZero(t *testing.T) {
    ledger := EconomicLedger{TotalPay: 0, AssessmentFee: 0, FailureCost: 0}
    if lp := ledger.NetProfit(); lp != 0 {
        t.Fatalf("expected 0 net profit, got %f", lp)
    }
}

func TestNetProfitPositive(t *testing.T) {
    ledger := EconomicLedger{TotalPay: 1000, AssessmentFee: 200, FailureCost: 150}
    expected := 650.0
    if lp := ledger.NetProfit(); lp != expected {
        t.Fatalf("expected %f net profit, got %f", expected, lp)
    }
}

func TestValidateNegative(t *testing.T) {
    ledger := EconomicLedger{TotalPay: -5, AssessmentFee: 10, FailureCost: 0}
    if err := ledger.Validate(); err == nil {
        t.Fatalf("expected validation error for negative totalPay")
    }
}

func TestNewEconomicLedgerValid(t *testing.T) {
    l, err := NewEconomicLedger(500, 50, 25)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if v := l.NetProfit(); v != 425.0 {
        t.Fatalf("expected 425 net profit, got %f", v)
    }
}

func TestNewEconomicLedgerInvalid(t *testing.T) {
    if _, err := NewEconomicLedger(300, -10, 5); err == nil {
        t.Fatalf("expected error for negative assessmentFee")
    }
}

func TestComputeNetProfit(t *testing.T) {
    l := EconomicLedger{TotalPay: 200, AssessmentFee: 30, FailureCost: 10}
    net, err := ComputeNetProfit(l)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if net != 160.0 {
        t.Fatalf("expected 160 net profit, got %f", net)
    }
}
