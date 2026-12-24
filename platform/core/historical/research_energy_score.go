package historical

import (
	"errors"
	"math"
	"sort"
	"strings"
)

type EnergyReport struct {
	Identity                         string
	Units                            []string
	N, D                             int
	ObservationTerm, PairTerm, Score float64
}

// EnsembleEnergy implements the empirical V-statistic of Gneiting & Raftery
// (2007), including diagonal zeros. Compare only identical units and outcomes.
func EnsembleEnergy(id string, units []string, x [][]float64, y []float64) (EnergyReport, error) {
	n, d := len(x), len(y)
	bad := errors.New("energy score shape, budget or arithmetic")
	if strings.TrimSpace(id) == "" || len(units) != d || n < 1 || n > 256 || d < 1 || d > 64 || n > 4194304/n/d {
		return EnergyReport{}, bad
	}
	for _, u := range units {
		if strings.TrimSpace(u) == "" {
			return EnergyReport{}, bad
		}
	}
	dist := func(a, b []float64) float64 {
		v := 0.
		for i, z := range a {
			v = math.Hypot(v, z-b[i])
		}
		return v
	}
	a := make([]float64, 0, n)
	b := make([]float64, 0, n*(n-1)/2)
	for i, row := range x {
		if len(row) != d {
			return EnergyReport{}, bad
		}
		a = append(a, dist(row, y))
		for j := 0; j < i; j++ {
			b = append(b, dist(row, x[j]))
		}
	}
	sum := func(v []float64, den float64) float64 {
		sort.Float64s(v)
		s := 0.
		for _, z := range v {
			s += z / den
		}
		return s
	}
	// Each unordered pair contributes twice to the ordered sum.
	first, pair := sum(a, float64(n)), sum(b, float64(n*n))
	score := first - pair
	if math.IsInf(score, 0) || math.IsNaN(score) || score < -1e-12*first {
		return EnergyReport{}, bad
	}
	// Allow relative roundoff up to 1e-12 of the observation term.
	return EnergyReport{id, append([]string(nil), units...), n, d, first, pair, math.Max(0, score)}, nil
}
