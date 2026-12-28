package strategy

import (
	"math"
	"sort"
)

// KILNECandidate represents a candidate evaluation vector for the Pareto selector.
// All numeric metrics are interpreted as: higher is better for NetReturn, Stability; lower is better for Drawdown, Cost, Complexity.
// Evidence indicates that the candidate has been validated; a false value results in the candidate being rejected.
type KILNE05KILNECandidate struct {
	ID         string
	NetReturn  float64
	Drawdown   float64
	Stability  float64
	Cost       float64
	Complexity float64
	Evidence   bool
	Metrics    map[string]float64 // optional additional metrics
}

// SelectPareto returns the set of non‑dominated candidates from the input slice.
// It applies hard rejection criteria: any NaN/Inf values or missing evidence cause the candidate to be excluded.
func KILNE05SelectPareto(candidates []KILNE05KILNECandidate) []KILNE05KILNECandidate {
	// First filter out invalid candidates
	valid := make([]KILNE05KILNECandidate, 0, len(candidates))
	for _, c := range candidates {
		if !KILNE05isValid(c) {
			continue
		}
		valid = append(valid, c)
	}

	n := len(valid)
	// mark which candidates are dominated
	dominated := make([]bool, n)
	for i := 0; i < n; i++ {
		if dominated[i] {
			continue
		}
		for j := 0; j < n; j++ {
			if i == j || dominated[j] {
				continue
			}
			if KILNE05dominates(valid[i], valid[j]) {
				dominated[j] = true
			} else if KILNE05dominates(valid[j], valid[i]) {
				dominated[i] = true
				break
			}
		}
	}

	front := make([]KILNE05KILNECandidate, 0)
	for i, dv := range dominated {
		if !dv {
			front = append(front, valid[i])
		}
	}

	// deterministic sorting by ID
	sort.Slice(front, func(i, j int) bool {
		return front[i].ID < front[j].ID
	})
	return front
}

// isValid checks numeric fields for NaN or Inf and that Evidence is true.
func KILNE05isValid(c KILNE05KILNECandidate) bool {
	if !c.Evidence {
		return false
	}
	v := []float64{c.NetReturn, c.Drawdown, c.Stability, c.Cost, c.Complexity}
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}

// dominates returns true if a dominates b according to the defined objective orientations.
// Returns true only if a is no worse on all metrics and strictly better on at least one.
func KILNE05dominates(a, b KILNE05KILNECandidate) bool {
	var aBetter, bBetter bool

	// NetReturn higher is better
	if a.NetReturn > b.NetReturn {
		aBetter = true
	} else if a.NetReturn < b.NetReturn {
		bBetter = true
	}
	// Drawdown lower is better
	if a.Drawdown < b.Drawdown {
		aBetter = true
	} else if a.Drawdown > b.Drawdown {
		bBetter = true
	}
	// Stability higher is better
	if a.Stability > b.Stability {
		aBetter = true
	} else if a.Stability < b.Stability {
		bBetter = true
	}
	// Cost lower is better
	if a.Cost < b.Cost {
		aBetter = true
	} else if a.Cost > b.Cost {
		bBetter = true
	}
	// Complexity lower is better
	if a.Complexity < b.Complexity {
		aBetter = true
	} else if a.Complexity > b.Complexity {
		bBetter = true
	}

	// If one side is better in any metric, it cannot dominate if the other side is better in another metric.
	if aBetter && !bBetter {
		return true
	}
	if bBetter && !aBetter {
		return false
	}
	// If metrics are equal across all objectives, neither dominates
	return false
}
