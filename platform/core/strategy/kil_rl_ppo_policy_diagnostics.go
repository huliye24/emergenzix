package strategy

import "math"

// KILRL19ValidationError signals that input probability vectors are invalid.
type KILRL19ValidationError struct{ msg string }

func (e *KILRL19ValidationError) Error() string { return e.msg }

// KILRL19Diagnostics holds computed results.
type KILRL19Diagnostics struct {
	KLOldNew float64
	KLNewOld float64
	Entropy  float64
	ClipFrac float64
}

// kilrl19Epsilon is the clipping threshold used when computing clip fraction.
const kilrl19Epsilon = 1e-7

// KILRL19ComputeDiagnostics validates the provided probability vectors, then calculates
// KL divergences, entropy and clip fraction. The slices must be non‑empty, equal
// length, contain non‑negative probabilities, and not contain zero in the
// denominator where a log term would be undefined.
func KILRL19ComputeDiagnostics(oldProb, newProb, legalProb []float64) (KILRL19Diagnostics, error) {
	if len(oldProb) == 0 || len(newProb) == 0 || len(legalProb) == 0 {
		return KILRL19Diagnostics{}, &KILRL19ValidationError{msg: "probability vectors cannot be empty"}
	}
	if len(oldProb) != len(newProb) || len(oldProb) != len(legalProb) {
		return KILRL19Diagnostics{}, &KILRL19ValidationError{msg: "probability vectors must be of equal length"}
	}
	var klOldNew, klNewOld, entropy float64
	clipCount := 0
	for i := 0; i < len(oldProb); i++ {
		p, q, l := oldProb[i], newProb[i], legalProb[i]
		if p < 0 || q < 0 || l < 0 {
			return KILRL19Diagnostics{}, &KILRL19ValidationError{msg: "negative probability detected"}
		}
		if p != 0 {
			if q == 0 {
				return KILRL19Diagnostics{}, &KILRL19ValidationError{msg: "KL undefined: new probability zero where old positive"}
			}
			klOldNew += p * math.Log(p/q)
		}
		if q != 0 {
			if p == 0 {
				return KILRL19Diagnostics{}, &KILRL19ValidationError{msg: "KL undefined: old zero where new positive"}
			}
			klNewOld += q * math.Log(q/p)
		}
		if l != 0 {
			entropy -= l * math.Log(l)
		}
		if q <= kilrl19Epsilon {
			clipCount++
		}
	}
	clipFrac := float64(clipCount) / float64(len(newProb))
	return KILRL19Diagnostics{KLOldNew: klOldNew, KLNewOld: klNewOld, Entropy: entropy, ClipFrac: clipFrac}, nil
}

// KILRL19Validate checks for basic properties of the probability vectors. It is
// separate from KILRL19ComputeDiagnostics so callers that need just validation can
// avoid the computational cost.
func KILRL19Validate(oldProb, newProb, legalProb []float64) error {
	if len(oldProb) == 0 || len(newProb) == 0 || len(legalProb) == 0 {
		return &KILRL19ValidationError{msg: "probability vectors cannot be empty"}
	}
	if len(oldProb) != len(newProb) || len(oldProb) != len(legalProb) {
		return &KILRL19ValidationError{msg: "probability vectors must be of equal length"}
	}
	for _, v := range append(append(oldProb, newProb...), legalProb...) {
		if v < 0 {
			return &KILRL19ValidationError{msg: "negative probability detected"}
		}
	}
	return nil
}
