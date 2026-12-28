package strategy

import (
	"errors"
	"fmt"
)

// KILSN02Config holds the frozen PCA subspace and preprocessing parameters.
type KILSN02Config struct {
	// Basis is a set of orthonormal basis vectors. Each inner slice
	// represents a basis vector and must have the same length as the
	// candidate vectors. The vectors must be orthonormal to each other.
	Basis [][]float64
	// Mean is the feature‑wise mean used during training. It must be
	// the same length as the candidate vectors.
	Mean []float64
	// Stddev is the feature‑wise standard deviation used during training.
	// It must be non‑zero for each component.
	Stddev []float64
}

// KILSN02Result contains the results of projecting the candidate
// vector onto the PCA subspace.
type KILSN02Result struct {
	// ExplainedEnergy is the squared norm of the projection
	// onto the subspace.
	ExplainedEnergy float64
	// ResidualEnergy is the squared norm of the residual
	// (candidate minus projection).
	ResidualEnergy float64
	// Knownness is the ratio between the explained energy and the
	// total energy; it lies in [0,1].
	Knownness float64
}

// KILSN02Project projects the candidate vector onto the frozen
// PCA subspace defined by cfg.  It returns a KILSN02Result or an
// error if dimensions are mismatched or a stddev component is zero.
func KILSN02Project(cfg KILSN02Config, candidate []float64) (*KILSN02Result, error) {
	d := len(candidate)
	if d == 0 {
		return nil, errors.New("candidate vector is empty")
	}
	if len(cfg.Mean) != d {
		return nil, fmt.Errorf("length mismatch between candidate and mean")
	}
	if len(cfg.Stddev) != d {
		return nil, fmt.Errorf("length mismatch between candidate and stddev")
	}
	// Validate basis dimension
	for i, b := range cfg.Basis {
		if len(b) != d {
			return nil, fmt.Errorf("basis vector length mismatch at index %d", i)
		}
	}

	// Center and scale candidate
	centered := make([]float64, d)
	for i := 0; i < d; i++ {
		if cfg.Stddev[i] == 0 {
			return nil, fmt.Errorf("stddev is zero at component %d", i)
		}
		centered[i] = (candidate[i] - cfg.Mean[i]) / cfg.Stddev[i]
	}

	// Total squared energy of centered vector
	totalEnergy := 0.0
	for _, v := range centered {
		totalEnergy += v * v
	}

	// Project onto orthonormal basis and compute explained energy
	explainedEnergy := 0.0
	for _, b := range cfg.Basis {
		dot := 0.0
		for j := 0; j < d; j++ {
			dot += b[j] * centered[j]
		}
		explainedEnergy += dot * dot
	}

	// Residual energy
	residualEnergy := totalEnergy - explainedEnergy
	if residualEnergy < 0 && residualEnergy > -1e-12 {
		// Numerical artefact
		residualEnergy = 0
	}
	if residualEnergy < 0 {
		// Should not happen for orthonormal basis
		return nil, errors.New("negative residual energy encountered")
	}

	// Knownness ratio
	knownness := 0.0
	if totalEnergy > 0 {
		knownness = explainedEnergy / totalEnergy
		if knownness < 0 {
			knownness = 0
		}
		if knownness > 1 {
			knownness = 1
		}
	}

	return &KILSN02Result{
		ExplainedEnergy: explainedEnergy,
		ResidualEnergy:  residualEnergy,
		Knownness:       knownness,
	}, nil
}
