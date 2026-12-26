package strategy

// KraClassicC270 implements logic to confirm a bottom range breakout.
// It evaluates whether the current price has crossed above a defined
// bottom level. The logic is intentionally simple for offline diagnostics.
// It returns true if a breakout has occurred.

type KraClassicC270 struct{}

// Confirm reports whether the given `current` price exceeds the provided
// `bottom` support level. A breakout is considered any price strictly
// greater than `bottom`.
func (k *KraClassicC270) Confirm(bottom, current float64) bool {
	return current > bottom
}
