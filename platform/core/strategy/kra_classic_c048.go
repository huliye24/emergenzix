package strategy

import (
	"errors"
	"math"
	"sort"
)

type T900x359C048Asset struct {
	ID        string
	Return    float64
	Liquidity float64
	Momentum  float64
	Exposure  float64
	Tradable  bool
}

type T900x359C048Result struct {
	EqualWeight       float64
	Momentum          float64
	LiquidityWeighted float64
	GrossLiquidity    float64
	SlippageCost      float64
	Net               float64
	DryUp             bool
	Status            string
	N                 int
}

func T900x359C048LiquidityFactor(assets []T900x359C048Asset, feeBps, dryUpHaircut float64) (T900x359C048Result, error) {
	out := T900x359C048Result{Status: "OK"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if len(assets) == 0 || len(assets) > 100000 || feeBps < 0 || feeBps > 10000 || !finite(feeBps) ||
		dryUpHaircut < 0 || dryUpHaircut > 1 || !finite(dryUpHaircut) {
		return out, errors.New("invalid liquidity-factor inputs")
	}
	var tradable []T900x359C048Asset
	seen := map[string]bool{}
	for _, a := range assets {
		if a.ID == "" || seen[a.ID] || !finite(a.Return) || !finite(a.Liquidity) || !finite(a.Momentum) || !finite(a.Exposure) || a.Liquidity < 0 || a.Exposure < 0 {
			return out, errors.New("invalid asset or duplicate ID")
		}
		seen[a.ID] = true
		if a.Tradable {
			tradable = append(tradable, a)
		}
	}
	if len(tradable) == 0 {
		out.Status = "UNKNOWN"
		return out, nil
	}
	n := float64(len(tradable))
	out.N = len(tradable)
	sumLiq, sumMoment := 0.0, 0.0
	for _, a := range tradable {
		out.EqualWeight += a.Return / n
		sumLiq += a.Liquidity
		sumMoment += a.Momentum
	}
	out.GrossLiquidity = sumLiq
	out.DryUp = sumLiq/float64(len(tradable)) < dryUpHaircut
	// Momentum baseline: long top half by momentum, equal weight inside.
	cp := append([]T900x359C048Asset(nil), tradable...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].Momentum == cp[j].Momentum {
			return cp[i].ID < cp[j].ID
		}
		return cp[i].Momentum > cp[j].Momentum
	})
	k := (len(cp) + 1) / 2
	for i := 0; i < k; i++ {
		out.Momentum += cp[i].Return / float64(k)
	}
	if sumLiq > 0 {
		for _, a := range tradable {
			out.LiquidityWeighted += a.Return * a.Liquidity / sumLiq
		}
	} else {
		out.Status = "UNKNOWN"
		out.LiquidityWeighted = math.NaN()
	}
	out.SlippageCost = (feeBps / 10000) * (1 + dryUpHaircut)
	out.Net = out.LiquidityWeighted - out.SlippageCost
	if math.IsNaN(out.Net) || math.IsInf(out.Net, 0) {
		out.Status = "UNKNOWN"
	}
	if out.DryUp {
		out.Status = "DRY_UP"
	}
	return out, nil
}
