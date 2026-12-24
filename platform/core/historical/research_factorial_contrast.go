package historical

import (
	"errors"
	"math"
	"sort"
)

type FactorialObservation struct {
	BlockID, Factor1, Factor2 string
	Outcome                   float64
	ContractID                string
}
type ContrastResult struct{ A, B, Interaction float64 }
type FactorialReport struct {
	Blocks  []string
	Effects map[string]ContrastResult
	Mean    ContrastResult
	Count   int
}

// FactorialContrasts uses equal weight per complete block, without imputation.
func FactorialContrasts(rows []FactorialObservation) (FactorialReport, error) {
	bad := errors.New("invalid factorial design or arithmetic")
	if len(rows) == 0 || len(rows) > 40000 || len(rows)%4 != 0 {
		return FactorialReport{}, bad
	}
	cells := map[string]map[string]float64{}
	for _, r := range rows {
		if r.BlockID == "" || r.ContractID == "" || r.ContractID != rows[0].ContractID || len(r.Factor1) != 1 || len(r.Factor2) != 1 || math.IsNaN(r.Outcome) || math.IsInf(r.Outcome, 0) {
			return FactorialReport{}, bad
		}
		k := r.Factor1 + r.Factor2
		switch k {
		case "00", "01", "10", "11":
		default:
			return FactorialReport{}, bad
		}
		m := cells[r.BlockID]
		if m == nil {
			m = map[string]float64{}
			cells[r.BlockID] = m
		}
		if _, ok := m[k]; ok {
			return FactorialReport{}, bad
		}
		m[k] = r.Outcome
	}
	out := FactorialReport{Effects: map[string]ContrastResult{}, Count: len(cells)}
	for id := range cells {
		out.Blocks = append(out.Blocks, id)
	}
	sort.Strings(out.Blocks)
	n := float64(out.Count)
	valid := func(v ContrastResult) bool {
		for _, x := range []float64{v.A, v.B, v.Interaction} {
			if math.IsInf(x, 0) || math.IsNaN(x) {
				return false
			}
		}
		return true
	}
	for _, id := range out.Blocks {
		m := cells[id]
		if len(m) != 4 {
			return FactorialReport{}, bad
		}
		a, b, c, d := m["00"], m["01"], m["10"], m["11"]
		v := ContrastResult{(c/2 + d/2) - (a/2 + b/2), (b/2 + d/2) - (a/2 + c/2), (d - c) - (b - a)}
		if !valid(v) {
			return FactorialReport{}, bad
		}
		out.Effects[id] = v
		out.Mean.A += v.A / n
		out.Mean.B += v.B / n
		out.Mean.Interaction += v.Interaction / n
	}
	if !valid(out.Mean) {
		return FactorialReport{}, bad
	}
	return out, nil
}
func ComputeContrasts(rows []FactorialObservation) (map[string]ContrastResult, error) {
	r, e := FactorialContrasts(rows)
	return r.Effects, e
}
