package historical

import (
	"fmt"
)

const eps = 1e-9

// KSLMixtureGap computes the weighted averages G, R, H for the provided
// game averages (a) and historical averages (h), using their respective
// weight slices aWeights and hWeights.
//
// G = Σ(ai * aWeights_i)
// R = Σ(ai * hWeights_i)  // game results weighted by historical weights
// H = Σ(hi * hWeights_i)  // historical actual weighted by historical weights
//
// The function returns the three weighted averages and the differences
//
//	diffR = R - G
//	diffH = H - R
//
// Validation rules:
//   - The length of a and aWeights must match.
//   - The length of h and hWeights must match.
//   - aWeights and hWeights must each sum to 1 (within eps tolerance).
//
// In case of any validation failure, a descriptive error is returned.
func KSLMixtureGap(a []float64, aWeights []float64, h []float64, hWeights []float64) (
	G, R, H float64,
	diffR, diffH float64,
	err error,
) {
	// Length checks
	if len(a) != len(aWeights) {
		return 0, 0, 0, 0, 0, fmt.Errorf("length mismatch: len(a)= %d vs len(aWeights)= %d", len(a), len(aWeights))
	}
	if len(h) != len(hWeights) {
		return 0, 0, 0, 0, 0, fmt.Errorf("length mismatch: len(h)= %d vs len(hWeights)= %d", len(h), len(hWeights))
	}

	// Helper to sum a slice
	sum := func(ws []float64) float64 {
		var s float64
		for _, w := range ws {
			s += w
		}
		return s
	}

	if diff := sum(aWeights) - 1; diff > eps || diff < -eps {
		return 0, 0, 0, 0, 0, fmt.Errorf("aWeights sum= %f is not 1", sum(aWeights))
	}
	if diff := sum(hWeights) - 1; diff > eps || diff < -eps {
		return 0, 0, 0, 0, 0, fmt.Errorf("hWeights sum= %f is not 1", sum(hWeights))
	}

	// Compute weighted sums
	for i := range a {
		G += a[i] * aWeights[i]
		R += a[i] * hWeights[i]
	}
	for i := range h {
		H += h[i] * hWeights[i]
	}

	diffR = R - G
	diffH = H - R
	return
}
