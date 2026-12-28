package strategy

import (
	"math"
	"testing"
)

func TestT900x347C034SizeFactorQualityAndConstraints(t *testing.T) {
	assets := []T900x347C034Asset{
		{ID: "A", Size: 1, Quality: 0.1, Liquidity: 10, Return: 0.4, Tradable: true},
		{ID: "B", Size: 2, Quality: 0.9, Liquidity: 10, Return: 0.1, Tradable: true},
		{ID: "C", Size: 3, Quality: 0.9, Liquidity: 10, Return: 0.2, Tradable: true},
		{ID: "D", Size: 100, Quality: 0.9, Liquidity: 10, Return: 0.05, Tradable: true},
		{ID: "E", Size: 200, Quality: 0.9, Liquidity: 10, Return: 0.05, Tradable: true},
		{ID: "F", Size: 0.5, Quality: 0.9, Liquidity: 0.1, Return: 0.9, Tradable: true},
		{ID: "G", Size: 0.4, Quality: 0.9, Liquidity: 10, Return: 0.9, Tradable: false},
	}
	before := append([]T900x347C034Asset(nil), assets...)
	res, err := T900x347C034SizeFactor(assets, 1, 10)
	if err != nil || res.Status != "OK" || res.N != 5 || math.Abs(res.Uncontrolled-0.15) > 1e-9 || math.Abs(res.QualityControlled-0.1) > 1e-9 || math.Abs(res.NetControlled-0.099) > 1e-9 {
		t.Fatalf("size factor wrong: %+v err=%v", res, err)
	}
	for i := range assets {
		if assets[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
}

func TestT900x347C034SizeFactorInsufficientAndInvalid(t *testing.T) {
	low, err := T900x347C034SizeFactor([]T900x347C034Asset{{ID: "A", Size: 1, Quality: 0.1, Liquidity: 10, Return: 0.1, Tradable: true}, {ID: "B", Size: 2, Quality: 0.9, Liquidity: 10, Return: 0.2, Tradable: true}}, 1, 0)
	if err != nil || low.Status != "INSUFFICIENT_QUALITY" {
		t.Fatalf("insufficient quality wrong: %+v err=%v", low, err)
	}
	if _, err := T900x347C034SizeFactor([]T900x347C034Asset{{ID: "A", Size: math.NaN(), Tradable: true}}, 0, 0); err == nil {
		t.Fatal("NaN size must reject")
	}
	if _, err := T900x347C034SizeFactor(nil, 0, 0); err == nil {
		t.Fatal("empty input must reject")
	}
}
