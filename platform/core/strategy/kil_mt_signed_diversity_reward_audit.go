package strategy

import "math"

// KILMT13Factor represents a single factor with an information coefficient (IC)
// and its pairwise correlation to other factors. The Correlations map
// uses the other factor's name as key and the correlation coefficient
// (range -1.0 to 1.0) as value.
//
// Example: if factor A has a correlation of 0.3 with factor B, the map
// contains {"B": 0.3}.
//
// The correlation matrix is assumed to be symmetric. If a correlation is
// missing for a pair, KILMT13EvaluateSignedDiversityReward returns an error.
type KILMT13Factor struct {
	Name         string
	IC           float64
	Correlations map[string]float64
}

// KILMT13EvaluateSignedDiversityReward computes a synthetic reward metric based
// on the signed maximum correlation discount and absolute redundancy
// penalty as described in the task description. The calculation is
// deterministic given identical input.
//
// The metric is defined as:
//
//	score = Σ IC - max(positive correlation) + max(|correlation|)
//
// If any correlation is missing in the provided matrix an error is
// returned.
func KILMT13EvaluateSignedDiversityReward(factors []KILMT13Factor) (float64, error) {
	if len(factors) == 0 {
		return 0, nil
	}
	sumIC := 0.0
	maxSignedCorr := 0.0
	maxAbsCorr := 0.0
	// Build a set of factor names for easy validation.
	names := make(map[string]struct{}, len(factors))
	for _, f := range factors {
		names[f.Name] = struct{}{}
	}
	for _, f := range factors {
		sumIC += f.IC
		// Validate that all correlations are present for other factors.
		for target := range names {
			if target == f.Name {
				continue
			}
			r, ok := f.Correlations[target]
			if !ok {
				return 0, &KILMT13CorrelationMissingError{KILMT13Factor: f.Name, Target: target}
			}
			if r > maxSignedCorr {
				maxSignedCorr = r
			}
			if math.Abs(r) > maxAbsCorr {
				maxAbsCorr = math.Abs(r)
			}
		}
	}
	score := sumIC - maxSignedCorr + maxAbsCorr
	// Clamp to reasonable numeric bounds to avoid pathological results.
	if score > math.MaxFloat64-1e9 {
		score = math.MaxFloat64 - 1e9
	} else if score < -math.MaxFloat64+1e9 {
		score = -math.MaxFloat64 + 1e9
	}
	return score, nil
}

// KILMT13CorrelationMissingError is returned when the correlation matrix does
// not contain an entry for a required factor pair.
type KILMT13CorrelationMissingError struct {
	KILMT13Factor string
	Target        string
}

func (e *KILMT13CorrelationMissingError) Error() string {
	return "correlation missing for factor " + e.KILMT13Factor + " and target " + e.Target
}

// Helper function to create a KILMT13Factor conveniently.
func NewKILMT13Factor(name string, ic float64, correlations map[string]float64) KILMT13Factor {
	return KILMT13Factor{Name: name, IC: ic, Correlations: correlations}
}

// Example usage in tests or client code:
// f1 := NewKILMT13Factor("A", 1.0, map[string]float64{"B": 0.5})
// f2 := NewKILMT13Factor("B", 1.0, map[string]float64{"A": 0.5})
// score, err := KILMT13EvaluateSignedDiversityReward([]KILMT13Factor{f1, f2})
