package risk

import (
	"math"
	"testing"
)

func portfolioBase() ConstitutionPortfolioInput {
	return ConstitutionPortfolioInput{
		Positions: []ConstitutionPosition{
			{Symbol: "BTCUSDT", Side: "long", Qty: 1, Entry: 100, Mark: 100, Stop: 90, BetaBTC: 1},
			{Symbol: "ETHUSDT", Side: "short", Qty: 1, Entry: 100, Mark: 100, Stop: 110, BetaBTC: 1},
		},
		Scenarios: []ConstitutionStressScenario{
			{Name: "risk_off", PriceShock: map[string]float64{"BTCUSDT": -0.20, "ETHUSDT": 0.20}},
		},
		RoundTripCostRate: 0.001,
		RiskBudgetUSDT:    30,
		MaintenanceMargin: 5,
		MarginBuffer:      2,
		AvailableMargin:   20,
	}
}

func TestConstitutionPortfolioTwoLegIsNotHedge(t *testing.T) {
	in := portfolioBase()
	rep, err := ConstitutionEvaluatePortfolioRisk(in)
	if err != nil {
		t.Fatal(err)
	}
	if rep.NetExposure != 0 || rep.NetBetaBTC != 0 {
		t.Fatalf("expected zero linear net exposure, got %+v", rep)
	}
	// Both legs lose in the simultaneous risk-off shock despite zero net notional.
	if rep.MaxStressLossUSDT < 20 {
		t.Fatalf("simultaneous stress loss missing: %+v", rep)
	}
	if rep.PlannedLossUSDT >= rep.MaxStressLossUSDT {
		t.Fatalf("planned loss must be separate from stress loss: %+v", rep)
	}
	if rep.State != ConstitutionPortfolioStressBreach || rep.NewRiskAllowed {
		t.Fatalf("stress breach not blocked: %+v", rep)
	}
}

func TestConstitutionPortfolioPlannedLossCostOnce(t *testing.T) {
	in := ConstitutionPortfolioInput{
		Orders:            []ConstitutionOrder{{ID: "o1", Symbol: "BTCUSDT", Side: "long", Qty: 1, Price: 100, Status: "open"}},
		Scenarios:         []ConstitutionStressScenario{{Name: "flat", PriceShock: map[string]float64{"BTCUSDT": 0}}},
		RoundTripCostRate: 0.01, RiskBudgetUSDT: 100, MaintenanceMargin: 0, MarginBuffer: 0, AvailableMargin: 100,
	}
	rep, err := ConstitutionEvaluatePortfolioRisk(in)
	if err != nil {
		t.Fatal(err)
	}
	if rep.GrossExposure != 100 || rep.PlannedLossUSDT != 1 || rep.MaxStressLossUSDT != 1 {
		t.Fatalf("order cost double-counted or omitted: %+v", rep)
	}
}

func TestConstitutionPortfolioMarginIsIndependent(t *testing.T) {
	in := portfolioBase()
	in.Scenarios[0].PriceShock["BTCUSDT"] = 0
	in.Scenarios[0].PriceShock["ETHUSDT"] = 0
	in.MaintenanceMargin = 5
	in.MarginBuffer = 2
	in.AvailableMargin = 6
	rep, err := ConstitutionEvaluatePortfolioRisk(in)
	if err != nil {
		t.Fatal(err)
	}
	if rep.MarginRequirement != 7 || rep.MarginShortfall != 1 {
		t.Fatalf("margin constraint wrong: %+v", rep)
	}
	if rep.MaxStressLossUSDT >= 1 {
		t.Fatalf("margin must not be double-counted as stress loss: %+v", rep)
	}
	if rep.State != ConstitutionPortfolioMarginBreach || rep.NewRiskAllowed {
		t.Fatalf("margin breach not blocked: %+v", rep)
	}
}

func TestConstitutionPortfolioOrdersAndPartialUnknown(t *testing.T) {
	in := portfolioBase()
	in.Orders = []ConstitutionOrder{
		{ID: "o1", Symbol: "BTCUSDT", Side: "long", Qty: 1, Price: 100, Status: "partial"},
		{ID: "o2", Symbol: "ETHUSDT", Side: "short", Qty: 1, Price: 100, Status: "unknown"},
	}
	in.Scenarios[0].PriceShock["BTCUSDT"] = 0
	in.Scenarios[0].PriceShock["ETHUSDT"] = 0
	rep, err := ConstitutionEvaluatePortfolioRisk(in)
	if err != nil {
		t.Fatal(err)
	}
	if rep.PartialOrders != 1 || rep.UnknownOrders != 1 || rep.OpenOrders != 0 {
		t.Fatalf("order classification wrong: %+v", rep)
	}
	if rep.State != ConstitutionPortfolioReconcile || rep.NewRiskAllowed {
		t.Fatalf("unknown order must block new risk: %+v", rep)
	}
	if rep.GrossExposure < 400 {
		t.Fatalf("non-terminal order exposure omitted: %+v", rep)
	}
}

func TestConstitutionPortfolioValidation(t *testing.T) {
	in := portfolioBase()
	in.Scenarios[0].PriceShock["BTCUSDT"] = math.NaN()
	if _, err := ConstitutionEvaluatePortfolioRisk(in); err == nil {
		t.Fatal("NaN shock accepted")
	}
	in = portfolioBase()
	delete(in.Scenarios[0].PriceShock, "ETHUSDT")
	if _, err := ConstitutionEvaluatePortfolioRisk(in); err == nil {
		t.Fatal("missing symbol shock accepted")
	}
	in = portfolioBase()
	in.Positions[0].Stop = math.Inf(1)
	if _, err := ConstitutionEvaluatePortfolioRisk(in); err == nil {
		t.Fatal("Inf stop accepted")
	}
	in = portfolioBase()
	orig := append([]ConstitutionPosition(nil), in.Positions...)
	if _, err := ConstitutionEvaluatePortfolioRisk(in); err != nil {
		t.Fatal(err)
	}
	for i := range orig {
		if orig[i] != in.Positions[i] {
			t.Fatalf("input mutated at %d", i)
		}
	}
}
