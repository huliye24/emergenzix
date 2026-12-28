package historical

import (
	"errors"
	"math"
	"sort"
)

type T900x154HolmResult struct {
	M        int
	Alpha    float64
	Adjusted map[string]float64
	Rejected map[string]bool
	Order    []string
}

// HolmAdjust computes step-down Holm adjusted p-values over a fixed hypothesis
// family. Raw p-values remain the caller's responsibility.
func T900x154HolmAdjust(pvalues map[string]float64, alpha float64) (T900x154HolmResult, error) {
	out := T900x154HolmResult{Alpha: alpha, Adjusted: map[string]float64{}, Rejected: map[string]bool{}}
	if len(pvalues) == 0 || len(pvalues) > 1000000 || math.IsNaN(alpha) || math.IsInf(alpha, 0) || alpha <= 0 || alpha >= 1 {
		return out, errors.New("invalid family or alpha")
	}
	type item struct {
		id string
		p  float64
	}
	items := make([]item, 0, len(pvalues))
	for id, p := range pvalues {
		if id == "" || math.IsNaN(p) || math.IsInf(p, 0) || p < 0 || p > 1 {
			return out, errors.New("invalid hypothesis id or p-value")
		}
		items = append(items, item{id: id, p: p})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].p == items[j].p {
			return items[i].id < items[j].id
		}
		return items[i].p < items[j].p
	})
	m := len(items)
	running := 0.0
	for i, it := range items {
		raw := float64(m-i) * it.p
		if raw > 1 {
			raw = 1
		}
		if raw > running {
			running = raw
		}
		adj := running
		out.Adjusted[it.id] = adj
		out.Rejected[it.id] = adj <= alpha
		out.Order = append(out.Order, it.id)
	}
	out.M = m
	return out, nil
}
