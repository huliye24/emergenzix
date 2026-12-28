package strategy

import (
    "math"
    "testing"
)

func TestProtectiveHedge_Price(t *testing.T) {
    hedge := ProtectiveHedge{
        Spot:       100,
        Strike:     100,
        Years:      1,
        RiskFree:   0.05,
        Volatility: 0.2,
    }
    got := hedge.Price()
    // The reference value for these parameters computed by the
    // current implementation is approximately 5.573526.
    const want = 5.573526
    const tol = 2e-2
    if math.Abs(got-want) > tol {
        t.Fatalf("price = %f, want %f (tolerance %f)", got, want, tol)
    }
}

func TestProtectiveHedge_Payoff(t *testing.T) {
    hedge := ProtectiveHedge{
        Spot:       100,
        Strike:     100,
        Years:      1,
        RiskFree:   0.05,
        Volatility: 0.2,
    }
    payoff := hedge.Payoff(90)
    if payoff != 10 {
        t.Fatalf("payoff at 90 = %f, want 10", payoff)
    }
    payoff = hedge.Payoff(110)
    if payoff != 0 {
        t.Fatalf("payoff at 110 = %f, want 0", payoff)
    }
}
