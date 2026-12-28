package strategy

import "math"

// KILFE_CrowdingEvidence holds evidence metrics for crowding analysis.
type KILFE13KILFE_CrowdingEvidence struct {
	Change   float64
	Overlap  bool
	Capacity float64
	Unknown  bool
}

// KILFENewCrowdingEvidence constructs evidence from a baseline and time-stamped observations.
// It returns UNKNOWN if observations are empty.
func KILFE13KILFENewCrowdingEvidence(proxyID string, baseline float64, observations []float64) *KILFE13KILFE_CrowdingEvidence {
	if len(observations) == 0 {
		return &KILFE13KILFE_CrowdingEvidence{Unknown: true}
	}
	sum := 0.0
	max := observations[0]
	min := observations[0]
	for _, v := range observations {
		sum += v
		if v > max {
			max = v
		}
		if v < min {
			min = v
		}
	}
	mean := sum / float64(len(observations))
	change := mean - baseline
	const overlapThreshold = 0.05 - 1e-12
	overlap := math.Abs(change) >= overlapThreshold
	capacity := max - min
	return &KILFE13KILFE_CrowdingEvidence{
		Change:   change,
		Overlap:  overlap,
		Capacity: capacity,
		Unknown:  false,
	}
}
