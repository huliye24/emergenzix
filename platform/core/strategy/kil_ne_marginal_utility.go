package strategy

import (
	"errors"
	"fmt"
	"math"
)

// KILNEPortfolioCandidate represents a portfolio candidate that has already been evaluated.
type KILNE10KILNEPortfolioCandidate struct {
	ID           string  // Measurement identity, used to match pairs.
	NetReturn    float64 // Cumulative return for the window.
	DownsideRisk float64 // Downside risk measure.
	Cost         float64 // Associated cost.
}

// EffectVector represents the effect of adding the strategy contribution,
// computed as candidate minus baseline.
type KILNE10EffectVector struct {
	NetReturnDiff    float64
	DownsideRiskDiff float64
	CostDiff         float64
	Support          bool // Whether the vector is supported (i.e. not NaN/Inf)
}

// KILNEComparePairedPortfolios compares two already-evaluated portfolio candidates
// by computing the effect vector (candidate minus baseline). The function enforces
// that both candidates share the same measurement identity and that no
// numeric overflow or unexpected values occur.
//
// It returns an error if the IDs differ, if the vectors contain NaN or Inf,
// or if any other invariant is violated.
func KILNE10KILNEComparePairedPortfolios(
	baseline, candidate KILNE10KILNEPortfolioCandidate,
) (KILNE10EffectVector, error) {
	if baseline.ID != candidate.ID {
		return KILNE10EffectVector{}, fmt.Errorf("mismatched measurement identity: %s vs %s", baseline.ID, candidate.ID)
	}

	ed := KILNE10EffectVector{
		NetReturnDiff:    candidate.NetReturn - baseline.NetReturn,
		DownsideRiskDiff: candidate.DownsideRisk - baseline.DownsideRisk,
		CostDiff:         candidate.Cost - baseline.Cost,
		Support:          true,
	}

	// Validate numeric consistency – reject NaN or Inf.
	if math.IsNaN(ed.NetReturnDiff) || math.IsNaN(ed.DownsideRiskDiff) || math.IsNaN(ed.CostDiff) ||
		math.IsInf(ed.NetReturnDiff, 0) || math.IsInf(ed.DownsideRiskDiff, 0) || math.IsInf(ed.CostDiff, 0) {
		return KILNE10EffectVector{}, errors.New("effect vector contains NaN or Inf values")
	}

	return ed, nil
}
