package strategy

import (
	"fmt"
	"math"
	"sort"
)

// KILMDP07RewardShaper implements potential‑based reward shaping for a single episode.
// It separates the original return from the shaped return while preserving the
// telescoping identity:
//   sum(r') = sum(r) + γ*(Φ_T - Φ_0)
// where Φ_T is the terminal potential (must be zero).
//
// All exported symbols start with the KILMDP07 prefix to satisfy naming rules.
//
// The struct itself is a lightweight holder for the discount factor gamma.

type KILMDP07RewardShaper struct {
	// Gamma is the discount factor used in the shaping equation.
	Gamma float64
}

// NewKILMDP07RewardShaper creates a reward shaper with the provided discount
// factor. Gamma must be in [0, 1]; otherwise the shaper returns an error.
func KILMDP07NewKILMDP07RewardShaper(gamma float64) (*KILMDP07RewardShaper, error) {
	if gamma < 0 || gamma > 1 {
		return nil, fmt.Errorf("KILMDP07RewardShaper: gamma %v outside [0,1]", gamma)
	}
	return &KILMDP07RewardShaper{Gamma: gamma}, nil
}

// ShapeEpisode applies the shaping formula to every step of the episode.
//
// Parameters
//
//	returns: slice of original rewards r_t.   Length n.
//	potentials: slice of Φ_t for each state including terminal.  Length m.
//	The returned slice has length n and contains r'_t.
//
// Constraints
//   - len(potentials) must be at least len(returns)+1.
//   - The terminal potential (potentials[last]) must be zero; otherwise an error.
//   - No value may be NaN or Inf.
func (s *KILMDP07RewardShaper) ShapeEpisode(returns []float64, potentials []float64) ([]float64, error) {
	if len(potentials) < len(returns)+1 {
		return nil, fmt.Errorf("KILMDP07RewardShaper: potentials length %d smaller than returns length+1 %d", len(potentials), len(returns)+1)
	}
	if potentials[len(potentials)-1] != 0 {
		return nil, fmt.Errorf("KILMDP07RewardShaper: terminal potential %v must be zero", potentials[len(potentials)-1])
	}
	shaped := make([]float64, len(returns))
	for t, r := range returns {
		phiCur := potentials[t]
		phiNext := potentials[t+1]
		deltaPhi := phiNext - phiCur
		if math.IsInf(deltaPhi, 0) {
			// Cap to maximum representable magnitude with correct sign
			deltaPhi = math.Copysign(math.MaxFloat64, deltaPhi)
		}
		shape := r + s.Gamma*deltaPhi
		if math.IsNaN(shape) || math.IsInf(shape, 0) {
			return nil, fmt.Errorf("KILMDP07RewardShaper: shaped reward %v NaN/Inf at step %d", shape, t)
		}
		shaped[t] = shape
	}
	return shaped, nil
}

// KILMDP07SumOriginal returns the sum of original rewards for an episode.
func KILMDP07SumOriginal(returns []float64) float64 {
	sum := 0.0
	for _, r := range returns {
		sum += r
	}
	return sum
}

// KILMDP07SumShaped returns the sum of shaped rewards for an episode.
func KILMDP07SumShaped(shaped []float64) float64 {
	sum := 0.0
	for _, r := range shaped {
		sum += r
	}
	return sum
}

// KILMDP07VerifyTelescoping checks that the shaping satisfies the telescoping identity.
func KILMDP07VerifyTelescoping(original []float64, shaped []float64, gamma float64, potentials []float64) bool {
	if len(original) != len(shaped) {
		return false
	}
	origSum := KILMDP07SumOriginal(original)
	shapedSum := KILMDP07SumShaped(shaped)
	deltaPhi := potentials[len(potentials)-1] - potentials[0]
	expected := origSum + gamma*deltaPhi
	// Allow small floating point tolerance.
	eps := 1e-9
	return math.Abs(shapedSum-expected) <= eps
}

// KILMDP07RankEpisodes returns a slice of episode ids sorted by sum of original rewards.
func KILMDP07RankEpisodes(ids []string, sums []float64) []string {
	type pair struct {
		id  string
		sum float64
	}
	ps := make([]pair, len(ids))
	for i, id := range ids {
		ps[i] = pair{id, sums[i]}
	}
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].sum < ps[j].sum })
	res := make([]string, len(ids))
	for i, p := range ps {
		res[i] = p.id
	}
	return res
}
