package strategy

import (
	"errors"
	"math"
	"sort"
)

type T900x347C034Asset struct {
	ID        string
	Size      float64
	Quality   float64
	Liquidity float64
	Return    float64
	Tradable  bool
}

type T900x347C034Result struct {
	N                 int
	Uncontrolled      float64
	QualityControlled float64
	Costs             float64
	NetControlled     float64
	Status            string
}

func T900x347c034Spread(assets []T900x347C034Asset) (float64, bool) {
	if len(assets) < 2 {
		return 0, false
	}
	cp := append([]T900x347C034Asset(nil), assets...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].Size == cp[j].Size {
			return cp[i].ID < cp[j].ID
		}
		return cp[i].Size < cp[j].Size
	})
	half := len(cp) / 2
	small, large := cp[:half], cp[half:]
	ms, ml := 0.0, 0.0
	for _, a := range small {
		ms += a.Return / float64(len(small))
	}
	for _, a := range large {
		ml += a.Return / float64(len(large))
	}
	return ms - ml, true
}

// C034SizeFactor compares a small-minus-large size spread before and after a
// simple quality filter while excluding untradable and illiquid assets.
func T900x347C034SizeFactor(assets []T900x347C034Asset, minLiquidity, feeBps float64) (T900x347C034Result, error) {
	out := T900x347C034Result{Status: "UNKNOWN"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if len(assets) == 0 || len(assets) > 100000 || minLiquidity < 0 || feeBps < 0 || feeBps > 10000 || !finite(minLiquidity) || !finite(feeBps) {
		return out, errors.New("invalid size-factor inputs")
	}
	seen := map[string]bool{}
	var eligible, quality []T900x347C034Asset
	for _, a := range assets {
		if a.ID == "" || seen[a.ID] || !finite(a.Size) || a.Size <= 0 || !finite(a.Quality) || !finite(a.Liquidity) || a.Liquidity < 0 || !finite(a.Return) {
			return out, errors.New("invalid asset or duplicate ID")
		}
		seen[a.ID] = true
		if !a.Tradable || a.Liquidity < minLiquidity {
			continue
		}
		eligible = append(eligible, a)
		if a.Quality >= 0.5 {
			quality = append(quality, a)
		}
	}
	raw, ok := T900x347c034Spread(eligible)
	if !ok {
		return out, nil
	}
	out.N = len(eligible)
	out.Uncontrolled = raw
	q, ok := T900x347c034Spread(quality)
	if !ok {
		out.Status = "INSUFFICIENT_QUALITY"
		return out, nil
	}
	out.QualityControlled = q
	out.Costs = feeBps / 10000
	out.NetControlled = q - out.Costs
	if !finite(out.Uncontrolled) || !finite(out.QualityControlled) || !finite(out.NetControlled) {
		return out, errors.New("size spread overflow")
	}
	out.Status = "OK"
	return out, nil
}
