package strategy

import (
	"errors"
	"math"
)

// KILFEFeatureArm defines a single arm score.
// It is used to compute pairwise factor synergy.
// Name should be one of: "B", "B+A", "B+C", "B+A+C".
// The zero value is not valid for comparison.
//
// Usage: pass a slice containing all non-deprecated arms.
// The function will validate the presence of all required arms.
//
// Example:
//  arms := []KILFEFeatureArm{{"B", 0.1},{"B+A",0.2},{"B+C",0.15},{"B+A+C",0.35}}
//  res,err := KILFEComputePairSynergy(arms)
//  fmt.Printf("Interaction: %v", res.Interaction)
//
// For best results, provide float64 values that represent some metric
// score or lift for the given arm.
//
// The synchronization logic avoids race conditions when\n\n
// KILFEFeatureArm captures the name and numeric score of an arm.
// It is intentionally small and comparable across packages.
//
// The Score is expected to be a finite float64; any NaN or Inf
// results in an error when computing the synergy.
//
// The struct is exported to allow callers to construct inline.

type KILFE09KILFEFeatureArm struct {
	Name  string
	Score float64
}

// KILFEInteractionResult is the output of ComputePairSynergy.
// LiftA is the effect of adding factor A in the presence of factor C.
// LiftC is the effect of adding factor C in the presence of factor A.
// Interaction is defined as (LiftC) - (C-B effect), quantifying
// whether the combined effect differs from additive expectations.

type KILFE09KILFEInteractionResult struct {
	Interaction float64
	LiftA       float64
	LiftC       float64
}

// KILFEComputePairSynergy computes the pairwise synergy of two
// candidate formula factors using the four‑arm ablation strategy
// B, B+A, B+C, B+A+C. It returns a KILFEInteractionResult or
// an error if the input is malformed.
func KILFE09KILFEComputePairSynergy(arms []KILFE09KILFEFeatureArm) (KILFE09KILFEInteractionResult, error) {
	m := map[string]float64{}
	for _, arm := range arms {
		if arm.Name == "" {
			return KILFE09KILFEInteractionResult{}, errors.New("arm name cannot be empty")
		}
		if _, exists := m[arm.Name]; exists {
			return KILFE09KILFEInteractionResult{}, errors.New("duplicate arm name " + arm.Name)
		}
		if math.IsNaN(arm.Score) || math.IsInf(arm.Score, 0) {
			return KILFE09KILFEInteractionResult{}, errors.New("score for arm " + arm.Name + " is non‑finite")
		}
		m[arm.Name] = arm.Score
	}
	// All required arms must be present.
	required := []string{"B", "B+A", "B+C", "B+A+C"}
	for _, r := range required {
		if _, ok := m[r]; !ok {
			return KILFE09KILFEInteractionResult{}, errors.New("required arm " + r + " missing")
		}
	}
	// Compute lifts.
	liftA := m["B+A+C"] - m["B+C"] // Effect of adding A given C present.
	liftC := m["B+A+C"] - m["B+A"] // Effect of adding C given A present.
	ctlnet := m["B+C"] - m["B"]    // Effect of adding C alone.
	interaction := liftC - ctlnet
	return KILFE09KILFEInteractionResult{Interaction: interaction, LiftA: liftA, LiftC: liftC}, nil
}
