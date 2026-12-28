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
	if err != nil || res.Status != "OK" || res.N != 2 || math.Abs(res.PortfolioReturn-0.05) > 1e-12 || math.Abs(res.ResidualBeta+0.5) > 1e-12 || math.Abs(res.FinancingCost-0.02) > 1e-12 || math.Abs(res.NetReturn-0.03) > 1e-12 {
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
