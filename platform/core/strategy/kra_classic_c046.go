package strategy

// PositionChange represents the change in price and the associated change in position
// for a single market observation.
//
// PriceChange is the absolute price movement. It may be positive (price increases)
// or negative (price decreases). PositionChange is the net change in position
// quantity. Positive means we increased our holding (long position) and
// negative means we reduced or went short.
//
// The structure is intentionally simple because it is only used for offline
// diagnostics.
//
// Example:
//   pc := NewPositionChange(5.0, -3.0) // price up, position down
//   if pc.Diverged() {
//       // detect a divergence
//   }
//
// The Diverged method returns true when price movement and position movement
// have opposite signs and neither is zero.
//
// A zero move is not considered a divergence because the market did not change.
//
// The struct and its methods are exported so that tests or future strategies
// can reuse this logic.
//
// NewPositionChange creates a new PositionChange instance.

type PositionChange struct {
    PriceChange    float64
    PositionChange float64
}

// NewPositionChange constructs a new PositionChange instance.
func NewPositionChange(priceChange, positionChange float64) *PositionChange {
    return &PositionChange{PriceChange: priceChange, PositionChange: positionChange}
}

// Diverged returns true if both the price change and the position change are
// non‑zero and have opposite signs.
func (pc *PositionChange) Diverged() bool {
    if pc.PriceChange == 0 || pc.PositionChange == 0 {
        return false
    }
    return (pc.PriceChange > 0 && pc.PositionChange < 0) || (pc.PriceChange < 0 && pc.PositionChange > 0)
}
