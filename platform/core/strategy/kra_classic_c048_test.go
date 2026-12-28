package strategy

import (
	"math"
	"testing"
)

func TestT900x359C048LiquidityFactorBaselines(t *testing.T) {
	assets := []T900x359C048Asset{
		{ID: "A", Return: 0.1, Liquidity: 10, Momentum: 2, Exposure: 1, Tradable: true},
		{ID: "B", Return: 0.2, Liquidity: 30, Momentum: 1, Exposure: 1, Tradable: true},
		{ID: "C", Return: 0.5, Liquidity: 0, Momentum: 5, Exposure: 1, Tradable: false},
	}
	before := append([]T900x359C048Asset(nil), assets...)
	res, err := T900x359C048LiquidityFactor(assets, 10, 0.2)
	if err != nil || res.N != 2 || math.Abs(res.EqualWeight-0.15) > 1e-12 || math.Abs(res.Momentum-0.1) > 1e-12 || math.Abs(res.LiquidityWeighted-0.175) > 1e-12 {
		t.Fatalf("baseline measures wrong: %+v err=%v", res, err)
	}
	if math.Abs(res.SlippageCost-0.0012) > 1e-12 || math.Abs(res.Net-(0.175-0.0012)) > 1e-12 || res.DryUp {
		t.Fatalf("slippage/net wrong: %+v", res)
	}
	for i := range assets {
		if assets[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
}

func TestT900x359C048LiquidityDryUpAndInvalid(t *testing.T) {
	low := []T900x359C048Asset{{ID: "A", Return: 0.1, Liquidity: 0.01, Momentum: 1, Exposure: 1, Tradable: true}, {ID: "B", Return: 0.2, Liquidity: 0.02, Momentum: 2, Exposure: 1, Tradable: true}}
	res, err := T900x359C048LiquidityFactor(low, 0, 0.1)
	if err != nil || !res.DryUp || res.Status != "DRY_UP" {
		t.Fatalf("dry-up not flagged: %+v err=%v", res, err)
	}
	none := []T900x359C048Asset{{ID: "A", Return: 0.1, Liquidity: 1, Momentum: 1, Exposure: 1, Tradable: false}}
	u, err := T900x359C048LiquidityFactor(none, 0, 0.1)
	if err != nil || u.Status != "UNKNOWN" {
		t.Fatalf("no tradable must be UNKNOWN: %+v err=%v", u, err)
	}
	if _, err := T900x359C048LiquidityFactor([]T900x359C048Asset{{ID: "A", Return: math.NaN(), Liquidity: 1, Tradable: true}}, 0, 0.1); err == nil {
		t.Fatal("NaN return must reject")
	}
	if _, err := T900x359C048LiquidityFactor([]T900x359C048Asset{{ID: "A", Return: 0.1, Liquidity: 1, Tradable: true}, {ID: "A", Return: 0.2, Liquidity: 1, Tradable: true}}, 0, 0.1); err == nil {
		t.Fatal("duplicate ID must reject")
	}
}
