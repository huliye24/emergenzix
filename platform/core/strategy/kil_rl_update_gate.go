package strategy

import (
	"errors"
	"math"
	"sync"
)

// Errors returned by UpdateGate.
var (
	KILRL06ErrPolicyUnchanged  = errors.New("policy unchanged")
	KILRL06ErrDuplicateEpisode = errors.New("duplicate episode ID")
	KILRL06ErrZeroGradient     = errors.New("gradient is all zeros")
	KILRL06ErrNonFinite        = errors.New("gradient contains non-finite values")
	KILRL06ErrNormExceeded     = errors.New("gradient norm exceeds limit")
)

// UpdateGate controls policy update operations. It ensures that updates
// respect bounded gradients, nominal policy changes, and single-use
// episode identifiers.
//
// The gate makes no external dependencies beyond the Go standard
// library and is safe for concurrent use.
// It does not perform any cryptographic checks; hashes are assumed
// to be supplied by the caller.

type KILRL06UpdateGate struct {
	mu           sync.Mutex
	seenEpisodes map[string]struct{}
	MaxStep      float64
	MaxNorm      float64
}

// NewUpdateGate creates a UpdateGate with the provided limits.
func KILRL06NewUpdateGate(maxStep, maxNorm float64) *KILRL06UpdateGate {
	return &KILRL06UpdateGate{
		seenEpisodes: make(map[string]struct{}),
		MaxStep:      maxStep,
		MaxNorm:      maxNorm,
	}
}

// ValidateUpdate checks a policy update request. It enforces the following:
//   - Before and after policy hashes must differ.
//   - EpisodeID must not have been seen before.
//   - Gradient must contain at least one non‑zero finite element.
//   - None of the gradient elements may be NaN or +/-Inf.
//   - Each element is clipped to the range [-MaxStep, MaxStep].
//   - The L2 norm of the clipped gradient must not exceed MaxNorm.
//
// On success, the function returns the clipped gradient and nil error.
func (ug *KILRL06UpdateGate) ValidateUpdate(beforeHash, afterHash, episodeID string, grad []float64) ([]float64, error) {
	ug.mu.Lock()
	defer ug.mu.Unlock()

	if beforeHash == afterHash {
		return nil, KILRL06ErrPolicyUnchanged
	}
	if _, exists := ug.seenEpisodes[episodeID]; exists {
		return nil, KILRL06ErrDuplicateEpisode
	}

	// Check gradient elements
	var anyNonZero bool
	clipped := make([]float64, len(grad))
	for i, v := range grad {
		if math.IsInf(v, 0) || math.IsNaN(v) {
			return nil, KILRL06ErrNonFinite
		}
		// clip
		c := v
		if c > ug.MaxStep {
			c = ug.MaxStep
		}
		if c < -ug.MaxStep {
			c = -ug.MaxStep
		}
		clipped[i] = c
		if c != 0 {
			anyNonZero = true
		}
	}
	if !anyNonZero {
		return nil, KILRL06ErrZeroGradient
	}

	// Compute L2 norm
	var sqsum float64
	for _, v := range clipped {
		sqsum += v * v
	}
	norm := math.Sqrt(sqsum)
	if norm > ug.MaxNorm {
		return nil, KILRL06ErrNormExceeded
	}

	ug.seenEpisodes[episodeID] = struct{}{}
	return clipped, nil
}
