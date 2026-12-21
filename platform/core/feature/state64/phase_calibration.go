package state64

import "fmt"

// PhaseCalibration encapsulates calibration comparison logic.
type PhaseCalibration struct{}

// PhaseCalibrationResult holds comparison statistics between candidate and fixed forecasts.
type PhaseCalibrationResult struct {
	Count   int
	CandSE  float64
	FixedSE float64
	Diff    float64 // difference between CandSE and FixedSE
}

// Evaluate compares candidate and fixed forecasts against labels.
// Returns a Result or an error if validation fails.
func (PhaseCalibration) Evaluate(candidate, fixed, labels map[string]int) (*PhaseCalibrationResult, error) {
	if len(candidate) != len(fixed) {
		return nil, fmt.Errorf("candidate and fixed ID counts differ")
	}
	if len(candidate) != len(labels) {
		return nil, fmt.Errorf("candidate/fixed and labels ID counts differ")
	}
	for id := range candidate {
		if _, ok := fixed[id]; !ok {
			return nil, fmt.Errorf("ID %s present in candidate but missing in fixed", id)
		}
		if _, ok := labels[id]; !ok {
			return nil, fmt.Errorf("ID %s present in candidate but missing in labels", id)
		}
	}
	var candSum, fixedSum float64
	for id, cand := range candidate {
		fixedVal := fixed[id]
		label := labels[id]
		if !validForecast(cand) || !validForecast(fixedVal) {
			return nil, fmt.Errorf("forecast for ID %s out of range", id)
		}
		diffCand := float64(label - cand)
		diffFixed := float64(label - fixedVal)
		candSum += diffCand * diffCand
		fixedSum += diffFixed * diffFixed
	}
	return &PhaseCalibrationResult{
		Count:   len(candidate),
		CandSE:  candSum,
		FixedSE: fixedSum,
		Diff:    candSum - fixedSum,
	}, nil
}

func validForecast(v int) bool {
	return v >= 0 && v <= 10000
}
