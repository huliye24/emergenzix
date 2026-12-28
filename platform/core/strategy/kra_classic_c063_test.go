package strategy

import (
	"math"
	"testing"
)

func TestKRAC063KRAClassicC063NetFunding(t *testing.T) {
	long := KRAC063KRAClassicC063Leg{Exchange: "A", Side: "long", FundingRate: 0.01, FeeBps: 2, LatencyMs: 100, FxToUSDT: 1}
	short := KRAC063KRAClassicC063Leg{Exchange: "B", Side: "short", FundingRate: 0.03, FeeBps: 3, LatencyMs: 200, FxToUSDT: 1}
	res, err := KRAC063KRAClassicC063Simulate(long, short, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.GrossFunding-20) > 1e-12 || math.Abs(res.Fees-0.5) > 1e-12 || res.LatencyMs != 300 || math.Abs(res.Net-19.5) > 1e-12 {
		t.Fatalf("spread wrong: %+v", res)
	}
}

func TestKRAC063KRAClassicC063FxLatencyAndNegativeNet(t *testing.T) {
	long := KRAC063KRAClassicC063Leg{Exchange: "A", Side: "long", FundingRate: 0.05, FeeBps: 10, LatencyMs: 0, FxToUSDT: 1}
	short := KRAC063KRAClassicC063Leg{Exchange: "B", Side: "short", FundingRate: 0.01, FeeBps: 10, LatencyMs: 0, FxToUSDT: 1.1}
	res, err := KRAC063KRAClassicC063Simulate(long, short, 1000)
	if err != nil || res.Net >= 0 || res.FxCost <= 0 {
		t.Fatalf("negative net/fx cost expected: %+v err=%v", res, err)
	}
}

func TestKRAC063KRAClassicC063Invalid(t *testing.T) {
	l := KRAC063KRAClassicC063Leg{Exchange: "A", Side: "long", FundingRate: 0.01, FeeBps: 1, LatencyMs: 1, FxToUSDT: 1}
	s := KRAC063KRAClassicC063Leg{Exchange: "B", Side: "short", FundingRate: 0.02, FeeBps: 1, LatencyMs: 1, FxToUSDT: 1}
	if _, err := KRAC063KRAClassicC063Simulate(l, s, 0); err == nil {
		t.Fatal("nonzero notional required")
	}
	s.Exchange = "A"
	if _, err := KRAC063KRAClassicC063Simulate(l, s, 100); err == nil {
		t.Fatal("same exchange must reject")
	}
	s.Exchange = "B"
	s.FxToUSDT = math.NaN()
	if _, err := KRAC063KRAClassicC063Simulate(l, s, 100); err == nil {
		t.Fatal("nonfinite FX must reject")
	}
}
