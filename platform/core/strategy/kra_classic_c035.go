package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
)

// AssetWeight pairs an instrument symbol with its fixed portfolio weight.
// The weight is expressed as a fraction summing to 1.0 across all assets.
// Zero or negative weights are considered invalid.
//
// Example: AssetWeight{Symbol: "BTCUSDT", Weight: 0.6}
//
// The struct is trivial and solely for test purposes.
//
// Owner discretion: this model may be replaced by more sophisticated
// basket management but is kept minimal for proof‑of‑concept.
// The package never logs or persists sensitive data.
// No runtime external calls are made.
//
// AssetWeight represents a static weighted asset in the strategy.
// Tolerance for weight sum validation: 1e‑6.
//
// The struct is exported so tests can instantiate directly.
//
// Author: Codex.
//
// End.
//
// Unit tests in kra_classic_c035_test.go verify expected behaviour.
// Go 1.22 – no special requirements.

type T900x349AssetWeight struct {
	Symbol string
	Weight float64
}

// KraClassicC035 implements the Strategy interface for a fixed‑weight
// multi‑asset basket. It does not generate real decisions but provides
// a deterministic scaffold for offline research tests.
// All exported methods are pure and side‑effect free.

type T900x349KraClassicC035 struct {
	basket []T900x349AssetWeight
}

// NewKraClassicC035 constructs a basket strategy. It validates that
// the sum of weights is close to 1.0 within a tolerance of 1e-6 and
// that no weight is zero or negative. Ordering of assets is preserved.
func T900x349NewKraClassicC035(basket []T900x349AssetWeight) (*T900x349KraClassicC035, error) {
	if len(basket) == 0 {
		return nil, errors.New("basket must contain at least one asset")
	}
	var sum float64
	for _, aw := range basket {
		if aw.Weight <= 0 {
			return nil, errors.New("asset weight must be positive")
		}
		sum += aw.Weight
	}
	if math.Abs(sum-1.0) > 1e-6 {
		return nil, errors.New("asset weights must sum to 1.0")
	}
	copyBasket := make([]T900x349AssetWeight, len(basket))
	copy(copyBasket, basket)
	return &T900x349KraClassicC035{basket: copyBasket}, nil
}

// ID returns the strategy identifier.
func (s *T900x349KraClassicC035) ID() string { return "C035" }

// Version returns the strategy version.
func (s *T900x349KraClassicC035) Version() int { return 1 }

// OnBar satisfies the Strategy interface. For an offline research
// prototype we simply return an empty slice of decisions.
func (s *T900x349KraClassicC035) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	return nil
}

// Basket returns an immutable copy of the configured weights.
func (s *T900x349KraClassicC035) Basket() []T900x349AssetWeight {
	out := make([]T900x349AssetWeight, len(s.basket))
	copy(out, s.basket)
	return out
}
