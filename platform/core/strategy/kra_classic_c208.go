package strategy

import (
	"math"
	"sort"
)

// ClassicC208 provides analysis of implied volatility term structure.
// The Analyze method accepts a map of expiry strings (e.g., "1M", "3M") to
// implied volatility values. It returns the absolute deviations between the
// nearest and farthest expiry pairs, representing short‑to‑medium and medium‑to‑long
// risk differentials.
//
// The implementation is intentionally simple and deterministic to enable
// unit‑testing without external data.
//
// Example input:
//   map["1M":0.2 "3M":0.22 "6M":0.25]
//
// Outputs:
//   NearDeviation = |0.2‑0.22| = 0.02
//   FarDeviation  = |0.25‑0.22| = 0.03
//
// The function silently ignores non‑"M" suffixed keys and requires at least
// three valid expiries; otherwise it returns zeroed deviations.
//
// This behaviour is sufficient for the repository's observational tests.

type ClassicC208 struct{}

// AnalysisResult captures the near and far deviations from the term structure.
type AnalysisResult struct {
	NearDeviation float64
	FarDeviation  float64
}

// Analyze computes the absolute differences between the two
// nearest neighbouring expiries and between the two farthest
// neighbouring expiries in the provided map. The expiries are
// parsed as integer months from keys ending with "M".
func (c *ClassicC208) Analyze(term map[string]float64) AnalysisResult {
	var months []float64
	vol := make(map[float64]float64)

	for k, v := range term {
		// Expect keys like "1M", "3M", drop any that do not match.
		if len(k) == 0 || k[len(k)-1] != 'M' {
			continue
		}
		// Parse numeric part.
		num := 0
		for _, ch := range k[:len(k)-1] {
			if ch >= '0' && ch <= '9' {
				num = num*10 + int(ch-'0')
			}
		}
		mt := float64(num)
		months = append(months, mt)
		vol[mt] = v
	}

	if len(months) < 3 {
		return AnalysisResult{}
	}
	sort.Float64s(months)

	// Near: difference between first two sorted expiries.
	nearDiff := math.Abs(vol[months[0]] - vol[months[1]])
	// Far: difference between last two sorted expiries.
	farDiff := math.Abs(vol[months[len(months)-1]] - vol[months[len(months)-2]])

	return AnalysisResult{NearDeviation: nearDiff, FarDeviation: farDiff}
}
