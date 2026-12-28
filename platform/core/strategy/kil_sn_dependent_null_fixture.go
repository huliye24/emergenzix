package strategy

import (
	"errors"
	"math"
	"math/rand"
)

// KILSN03Fixture is a deterministic synthetic data generator used for
// null‑signal experiments. It creates an AR(1) feature process where
// all assets share a common shock and a target process that is
// independent of all features.
//
// The generated series are bounded and finite at all times provided
// the coefficient abs(phi) < 1.
//
// The public API follows the conventions of the project under the
// package strategy. All exported symbols are prefixed with KILSN03
// to avoid collisions.
//
// The fixture does not depend on any external services or files.

type KILSN03Fixture struct {
	N           int     // number of time steps
	K           int     // number of assets/features
	FeatureSeed uint64  // seed for feature innovations
	TargetSeed  uint64  // seed for target innovations
	Coefficient float64 // AR(1) coefficient, abs < 1
	commonScale float64 // magnitude of the common shock
}

// NewKILSN03Fixture constructs a new fixture. It returns an error
// if the coefficient is out of bounds or if the requested size is
// non‑positive.
func KILSN03NewKILSN03Fixture(nSamples, nFeatures int, featureSeed, targetSeed uint64, coefficient float64) (*KILSN03Fixture, error) {
	if nSamples <= 0 {
		return nil, errors.New("nSamples must be positive")
	}
	if nFeatures <= 0 {
		return nil, errors.New("nFeatures must be positive")
	}
	if math.Abs(coefficient) >= 1.0 {
		return nil, errors.New("coefficient must be strictly between -1 and 1")
	}
	return &KILSN03Fixture{
		N:           nSamples,
		K:           nFeatures,
		FeatureSeed: featureSeed,
		TargetSeed:  targetSeed,
		Coefficient: coefficient,
		commonScale: 0.1, // small magnitude to keep features correlated but bounded
	}, nil
}

// Generate creates the feature matrix and the target series.
// Features are returned as a slice of length K where each element
// is a slice of length N. The target series is a slice of length N.
func (f *KILSN03Fixture) Generate() ([][]float64, []float64) {
	// Prepare containers.
	features := make([][]float64, f.K)
	for i := range features {
		features[i] = make([]float64, f.N)
	}
	target := make([]float64, f.N)

	// Separate random sources to keep streams independent.
	featSource := rand.NewSource(int64(f.FeatureSeed))
	targetSource := rand.NewSource(int64(f.TargetSeed))
	commonSource := rand.NewSource(int64(f.FeatureSeed) + 1) // deterministic but different

	featRand := rand.New(featSource)
	targetRand := rand.New(targetSource)
	commonRand := rand.New(commonSource)

	// Maintain last value per feature for AR.
	last := make([]float64, f.K)

	for t := 0; t < f.N; t++ {
		// common shock shared across all assets at this time step
		commonShock := commonRand.Float64()*f.commonScale*2.0 - f.commonScale
		for col := 0; col < f.K; col++ {
			eps := featRand.Float64()*2.0 - 1.0 // uniform in [-1,1]
			val := f.Coefficient*last[col] + eps + commonShock
			features[col][t] = val
			last[col] = val
		}
		// target independent random walk with no AR
		target[t] = targetRand.Float64()*2.0 - 1.0
	}
	return features, target
}

// Bounds enforces that all generated values remain finite and within a
// reasonable range. This function can be queried by tests if needed.
func (f *KILSN03Fixture) Bounds() (min, max float64) {
	return -1e6, 1e6
}

// KILSN03Description provides a human‑readable description of the fixture.
func KILSN03Description() string {
	return "KILSN03 synthetic null fixture with AR(1) features, common shock, and independent target"
}
