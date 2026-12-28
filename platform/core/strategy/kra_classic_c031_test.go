package strategy

import (
	"math"
	"testing"
)

func TestT900x345C031BettingAgainstBetaNeutralAndCosts(t *testing.T) {
	assets := []T900x345C031Asset{
		{ID: "LOW", Return: 0.1, BetaTraining: 0.5, Tradable: true},
		{ID: "HIGH", Return: 0.0, BetaTraining: 1.5, Tradable: true},
		{ID: "DEAD", Return: 9.0, BetaTraining: 2.0, Tradable: false},
	}
	res, err := T900x345C031BettingAgainstBeta(assets, 0.02)
	if err != nil || res.Status != "OK" || res.N != 2 || math.Abs(res.PortfolioReturn-0.075) > 1e-12 || math.Abs(res.ResidualBeta) > 1e-12 || math.Abs(res.FinancingCost-0.02) > 1e-12 || math.Abs(res.NetReturn-0.055) > 1e-12 {
		t.Fatalf("BAB stats wrong: %+v err=%v", res, err)
	}
	// Same frozen betas with a different out-of-sample return keep weights.
	assets[1].Return = 0.1
	res2, _ := T900x345C031BettingAgainstBeta(assets, 0.02)
	if res2.ResidualBeta != res.ResidualBeta || res2.FinancingCost != res.FinancingCost {
		t.Fatal("frozen beta weights changed with outcome")
	}
	if res2.PortfolioReturn >= res.PortfolioReturn {
		t.Fatal("out-of-sample return change not reflected")
	}
}

func TestT900x345C031BettingAgainstBetaInvalidAndNoMutation(t *testing.T) {
	assets := []T900x345C031Asset{{ID: "A", Return: 0.1, BetaTraining: 0.5, Tradable: true}}
	before := append([]T900x345C031Asset(nil), assets...)
	u, err := T900x345C031BettingAgainstBeta(assets, 0.02)
	if err != nil || u.Status != "UNKNOWN" || u.N != 0 {
		t.Fatalf("insufficient assets must be UNKNOWN: %+v err=%v", u, err)
	}
	for i := range assets {
		if assets[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
	bad := []T900x345C031Asset{{ID: "A", Return: math.NaN(), BetaTraining: 1, Tradable: true}}
	if _, err := T900x345C031BettingAgainstBeta(bad, 0.02); err == nil {
		t.Fatal("NaN return must reject")
	}
	if _, err := T900x345C031BettingAgainstBeta(assets, -1); err == nil {
		t.Fatal("negative financing rate must reject")
	}
}

func TestC031OldResidualBeta(t *testing.T) {
	v := []T900x345C031Asset{{ID: "a", BetaTraining: .5, Tradable: true}, {ID: "b", BetaTraining: 1.5, Tradable: true}}
	r, e := T900x345C031BettingAgainstBeta(v, 0)
	if e != nil || math.Abs(r.ResidualBeta) > 1e-12 || math.Abs(r.GrossExposure-1) > 1e-12 {
		t.Fatal(r, e)
	}
}

func TestC031FrozenNeutralOOS(t *testing.T) {
	id := C031Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "VENUE", "MICRO_BETA", "BASIS_POINTS", "UTC_UNIX_MS"}
	p := C031Plan{id, 1, 10, 12, 20, 30, 35, 4, 8, []C031Estimate{{"low", "r1", 11, 500000, true, true}, {"high", "r2", 12, 1500000, true, true}}}
	rows := []C031Outcome{{id, "low", C031PlanSHA(p), 20, 30, 31, 100, true}, {id, "high", C031PlanSHA(p), 20, 30, 31, -40, true}}
	r, e := C031Audit(p, rows)
	if e != nil || r.Gross != "1" || r.ResidualTrainingBeta != "0" || r.Weights[0].ExactWeight != "3/4" || r.Weights[1].ExactWeight != "-1/4" || r.RawBP != "85" || r.CostBP != "5" || r.NetBP != "80" || r.TradingPermitted {
		t.Fatal(r, e)
	}
	rows[0].ReturnBP = -100
	q, e := C031Audit(p, rows)
	if e != nil || q.RawBP != "-65" || q.Weights[0] != r.Weights[0] {
		t.Fatal(q, e)
	}
	rows[0].AvailableAt = 36
	rows[0].ReturnBP = 9999999
	q, e = C031Audit(p, rows)
	if e != nil || q.Missing != 1 || q.RawBP != "" || q.Weights[0] != r.Weights[0] {
		t.Fatal(q, e)
	}
	p.Estimates[0].BetaMicro = 600000
	if _, e := C031Audit(p, rows); e == nil {
		t.Fatal("posthoc beta accepted")
	}
}
func TestC031PositiveSameSideAndNegativeCost(t *testing.T) {
	a := []T900x345C031Asset{{ID: "x", BetaTraining: .2, Tradable: true}, {ID: "y", BetaTraining: .8, Tradable: true}}
	r, e := T900x345C031BettingAgainstBeta(a, 0)
	if e != nil || r.ResidualBeta != 0 || r.GrossExposure != 1 {
		t.Fatal(r, e)
	}
	a[0].Financing = -1
	if _, e := T900x345C031BettingAgainstBeta(a, 0); e == nil {
		t.Fatal("negative financing")
	}
}

func TestC031InvalidUTF8PlanIdentity(t *testing.T) {
	id := C031Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "VENUE", "MICRO_BETA", "BASIS_POINTS", "UTC_UNIX_MS"}
	p := C031Plan{id, 1, 10, 12, 20, 30, 35, 4, 8, []C031Estimate{{"low", "r1", 11, 500000, true, true}, {"high", "r2", 12, 1500000, true, true}}}
	p.Estimates[0].Asset = string([]byte{0xff})
	if C031PlanSHA(p) != "" {
		t.Error("malformed asset ID hashed rather than rejected")
	}
	p.Estimates[0].Asset = "low"
	p.Estimates[0].ReceiptID = string([]byte{0xfe})
	if C031PlanSHA(p) != "" {
		t.Error("malformed receipt ID hashed rather than rejected")
	}
	if _, e := T900x345C031BettingAgainstBeta([]T900x345C031Asset{{ID: string([]byte{0xff}), BetaTraining: .5, Tradable: true}}, 0); e == nil {
		t.Error("legacy malformed ID accepted")
	}
}

func TestC031ActualOOSAndCostRemainUnknown(t *testing.T) {
	id := C031Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "VENUE", "MICRO_BETA", "BASIS_POINTS", "UTC_UNIX_MS"}
	p := C031Plan{id, 1, 10, 12, 20, 30, 35, 4, 8, []C031Estimate{{"low", "r1", 11, 500000, true, true}, {"high", "r2", 12, 1500000, true, true}}}
	rows := []C031Outcome{{id, "low", C031PlanSHA(p), 20, 30, 31, 100, true}, {id, "high", C031PlanSHA(p), 20, 30, 31, -40, true}}
	r, e := C031Audit(p, rows)
	if e != nil || r.ResidualTrainingBeta != "0" || r.ResidualOOSBetaStatus != "UNKNOWN_NO_OOS_MARKET_EVIDENCE" || r.ActualFinancingStatus != "UNKNOWN_NO_ACTUAL_FINANCING_EVIDENCE" || r.ActualCostStatus != "UNKNOWN_NO_ACTUAL_COST_EVIDENCE" {
		t.Fatal(r, e)
	}
}
