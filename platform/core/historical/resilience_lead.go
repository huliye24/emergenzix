package historical

// ResilienceLead analyzes a sequence of generation-wise advantage values.
// It provides metrics for adaptation, erosion, recovery, persistence
// and improvement. The implementation is intentionally lightweight and
// deterministic – suitable for unit testing with synthetic data.
//
// The advantage is expressed as a float64 where positive values
// indicate a paired advantage and negative values indicate the
// imitator gaining the upper hand.
//
// All indices are zero‑based and refer to the generation number in
// the Advantage slice.

type ResilienceLead struct {
	// Advantage holds the paired advantage per generation.
	Advantage []float64
}

// New creates a new ResilienceLead instance.
func New(adv []float64) *ResilienceLead {
	return &ResilienceLead{Advantage: adv}
}

// FirstObservableAdaptation returns the first generation where the
// advantage becomes non‑positive for the first time. If the advantage
// stays positive throughout, the result is -1.
func (r *ResilienceLead) FirstObservableAdaptation() int {
	for i, v := range r.Advantage {
		if v <= 0 {
			return i
		}
	}
	return -1
}

// FirstSupportedErosion returns the first generation where the
// advantage has dropped below 90% of the initial positive advantage.
// If the advantage never erodes, the result is -1.
func (r *ResilienceLead) FirstSupportedErosion() int {
	if len(r.Advantage) == 0 {
		return -1
	}
	initial := r.Advantage[0]
	if initial <= 0 {
		return -1
	}
	threshold := 0.9 * initial
	for i, v := range r.Advantage[1:] {
		if v < threshold {
			return i + 1
		}
	}
	return -1
}

// RecoveryAfterResponse reports whether there exists a generation
// after the first erosion where the advantage becomes positive again.
func (r *ResilienceLead) RecoveryAfterResponse() bool {
	erosion := r.FirstSupportedErosion()
	if erosion == -1 {
		return false
	}
	for _, v := range r.Advantage[erosion+1:] {
		if v > 0 {
			return true
		}
	}
	return false
}

// PersistenceAgainstAnotherUpdate reports whether, after a recovery
// (positive advantage) following an erosion, the advantage remains
// positive for all subsequent generations.
func (r *ResilienceLead) PersistenceAgainstAnotherUpdate() bool {
	erosion := r.FirstSupportedErosion()
	if erosion == -1 {
		return false
	}
	// find first positive after erosion
	persistIndex := -1
	for i, v := range r.Advantage[erosion+1:] {
		if v > 0 {
			persistIndex = erosion + 1 + i
			break
		}
	}
	if persistIndex == -1 {
		return false
	}
	for _, v := range r.Advantage[persistIndex+1:] {
		if v <= 0 {
			return false
		}
	}
	return true
}

// GrossImprovement returns the difference between the last and first
// advantage values in the sequence. If the sequence is empty, the
// result is 0.
func (r *ResilienceLead) GrossImprovement() float64 {
	if len(r.Advantage) == 0 {
		return 0
	}
	return r.Advantage[len(r.Advantage)-1] - r.Advantage[0]
}

// NetImprovement is identical to GrossImprovement in this simplified
// implementation. It is kept distinct for potential future expansion.
func (r *ResilienceLead) NetImprovement() float64 {
	return r.GrossImprovement()
}

// ComputeUsedSeparately returns the number of generations processed –
// effectively the count of advantage values. It mirrors the number of
// compute operations that would have been required to evaluate the
// sequence.
func (r *ResilienceLead) ComputeUsedSeparately() int {
	return len(r.Advantage)
}
