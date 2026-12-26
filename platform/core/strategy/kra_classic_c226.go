package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KraClassicC226 implements a simple deterministic strategy placeholder.
// It demonstrates the main structure expected by the strategy registry.
// The strategy is intentionally minimal for this exercise.

// ID returns the unique identifier of the strategy.
func (k *KraClassicC226) ID() string { return "kra_classic_c226" }

// Version returns the current version number.
func (k *KraClassicC226) Version() int { return 1 }

// OnBar evaluates each new bar and returns decisions. This implementation
// performs no trading logic and therefore returns an empty slice.
func (k *KraClassicC226) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }

// KraClassicC226 is the concrete strategy type.
// No state is required beyond the interface implementation.
// The type is exported so that external packages can create variations
// if needed without modifying this file.

type KraClassicC226 struct{}

// Ensure KraClassicC226 satisfies Strategy interface.
var _ Strategy = (*KraClassicC226)(nil)
