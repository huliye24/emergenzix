package historical

import "fmt"

// Report holds comparison results for one asset dimension.
// Comparable indicates that the dimension had a valid scale and could be compared.
// Direction is -1, 0, or +1 indicating a decrease, no change, or increase.
// NormChange is the normalized difference (curr - ref) / scale.
// Support indicates whether the change is significant enough to support reporting.
// Missing indicates the dimension was absent in current snapshot.
// Unknown indicates missing reference or other failure.
// The struct can be expanded as needed.

type ME13Report struct {
	Comparable  bool
	Direction   int
	NormChange  float64
	Significant bool
	Support     bool
	Missing     bool
	Unknown     bool
}

// DriftResult aggregates per-dimension reports.
// Keys are dimension identifiers.

type ME13DriftResult map[string]ME13Report

// CompareProfiles compares frozen reference profile to current snapshot.
// ref and cur map dimension->value.
// scale map dimension->training scale.
// threshold is significant change threshold (absolute normalized value).
// minSample is minimum expected sample count; sampleCount param must be provided.
// sampleCount is number of observations used to compute current snapshot.
// Returns DriftResult or error if validation fails.
func ME13CompareProfiles(ref, cur map[string]float64, scale map[string]float64, threshold float64, minSample, sampleCount int) (ME13DriftResult, error) {
	if sampleCount < minSample {
		return nil, fmt.Errorf("insufficient samples: %d < %d", sampleCount, minSample)
	}
	result := make(ME13DriftResult)
	for dim, refVal := range ref {
		curVal, ok := cur[dim]
		if !ok {
			result[dim] = ME13Report{Comparable: false, Missing: true}
			continue
		}
		s, ok := scale[dim]
		if !ok {
			// if no scale provided, treat as incomparable
			result[dim] = ME13Report{Comparable: false, Unknown: true}
			continue
		}
		if s == 0 {
			result[dim] = ME13Report{Comparable: false, Unknown: true}
			continue
		}
		diff := curVal - refVal
		norm := diff / s
		dir := 0
		if diff > 1e-9 {
			dir = 1
		} else if diff < -1e-9 {
			dir = -1
		}
		sig := false
		if ME13abs(norm) >= threshold {
			sig = true
		}
		result[dim] = ME13Report{Comparable: true, Direction: dir, NormChange: norm, Significant: sig, Support: sig}
	}
	// check for extra dimensions in cur not in ref
	for dim := range cur {
		if _, ok := ref[dim]; !ok {
			result[dim] = ME13Report{Comparable: false, Missing: false, Unknown: true}
		}
	}
	return result, nil
}

func ME13abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
