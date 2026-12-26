package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC278 is the concrete implementation type. It requires no
// internal state to satisfy the Strategy contract in this demonstration.
// Users may embed additional fields when expanding the strategy.

type KRAClassicC278 struct{}

// ID returns the unique identifier for this strategy. The ID follows the
// convention used by the rest of the codebase (lowercase, underscore
// separated).
func (k *KRAClassicC278) ID() string { return "kra_classic_c278" }

// Version returns the current algorithmic version. Versioning is used by the
// registry to ensure deterministic resolution.
func (k *KRAClassicC278) Version() int { return 1 }

// OnBar receives market data and context, and returns a slice of decisions.
// For now the strategy produces no actionable intent – the empty slice
// represents a conservative “wait” stance.
func (k *KRAClassicC278) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }

// The type satisfies the Strategy interface. The zero value is usable.
var _ Strategy = (*KRAClassicC278)(nil)

// KRAClassicC278 implements the Strategy interface for the C278 research
// hypothesis. The strategy is intentionally lightweight – it validates the
// registration and basic API contract, but does not perform real market
// calculations. Off‑chain logic may be added later without breaking the
// interface.
